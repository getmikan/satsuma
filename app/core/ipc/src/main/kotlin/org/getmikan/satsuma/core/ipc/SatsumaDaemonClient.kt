package org.getmikan.satsuma.core.ipc

import java.time.Clock
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.withContext
import kotlinx.serialization.KSerializer
import kotlinx.serialization.json.JsonElement
import okhttp3.OkHttpClient
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.common.shell.RootShell
import org.getmikan.satsuma.core.ipc.events.DaemonEventStream
import org.getmikan.satsuma.core.ipc.handshake.AuthHandshake
import org.getmikan.satsuma.core.ipc.rpc.DaemonNotListeningException
import org.getmikan.satsuma.core.ipc.rpc.JsonRpcTransport
import org.getmikan.satsuma.core.ipc.rpc.RpcUnauthorizedException
import org.getmikan.satsuma.core.ipc.session.DaemonSession
import org.getmikan.satsuma.core.model.AgeKeyResult
import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateResult
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.GuardStatus
import org.getmikan.satsuma.core.model.InstalledPackage
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.LogsTailResult
import org.getmikan.satsuma.core.model.NetworkReport
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.Ok
import org.getmikan.satsuma.core.model.PackageList
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ProfileList
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.ValidationResult
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.rpc.AgeKeyParams
import org.getmikan.satsuma.core.model.rpc.CoreUpdateParams
import org.getmikan.satsuma.core.model.rpc.IdParams
import org.getmikan.satsuma.core.model.rpc.LogsTailParams
import org.getmikan.satsuma.core.model.rpc.ProfilePutParams
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcMethods
import org.getmikan.satsuma.core.model.rpc.SatsumaJson
import org.getmikan.satsuma.core.model.rpc.SettingsUpdateParams
import org.getmikan.satsuma.core.model.rpc.ValidateParams

/**
 * [SatsumaDaemonApi] over the loopback app channel: su auth-issue handshake, JSON-RPC over h2c
 * ([rpcHttpClient]) and the /events WebSocket over HTTP/1.1 ([eventsHttpClient]).
 *
 * Main-safe: every call and the event decoding leave the caller's dispatcher, so the QS tile, a
 * broadcast receiver or a view model may call it from the main thread.
 */
class SatsumaDaemonClient(
    rootShell: RootShell,
    rpcHttpClient: OkHttpClient,
    eventsHttpClient: OkHttpClient,
    clock: Clock,
    logger: Logger,
    private val dispatchers: AppDispatchers,
    reconnect: BackoffPolicy = BackoffPolicy.Reconnect,
) : SatsumaDaemonApi {
    private val json = SatsumaJson.default
    private val session = DaemonSession(AuthHandshake(rootShell, json, clock), clock)
    private val transport = JsonRpcTransport(rpcHttpClient, json, dispatchers)
    private val eventStream = DaemonEventStream(session, eventsHttpClient, json, logger, reconnect, dispatchers)

    override val connection: StateFlow<DaemonConnectionState> = session.state

    override suspend fun connect() = withContext(dispatchers.io) { session.connect() }

    override fun events(types: Set<String>): Flow<DaemonEvent> = eventStream.events(types)

    override suspend fun status(): DaemonStatus = call(RpcMethods.DAEMON_STATUS, DaemonStatus.serializer())

    override suspend fun startProxy(): DaemonStatus = call(RpcMethods.PROXY_START, DaemonStatus.serializer())

    override suspend fun stopProxy(): DaemonStatus = call(RpcMethods.PROXY_STOP, DaemonStatus.serializer())

    override suspend fun restartProxy(): DaemonStatus = call(RpcMethods.PROXY_RESTART, DaemonStatus.serializer())

    override suspend fun settings(): Settings = call(RpcMethods.SETTINGS_GET, Settings.serializer())

    override suspend fun updateSettings(settings: Settings): Settings = call(
        RpcMethods.SETTINGS_UPDATE,
        Settings.serializer(),
        params(SettingsUpdateParams.serializer(), SettingsUpdateParams(settings)),
    )

    override suspend fun profiles(): List<ProfileInfo> =
        call(RpcMethods.PROFILES_LIST, ProfileList.serializer()).profiles

    override suspend fun profile(id: String): ProfileContent =
        call(RpcMethods.PROFILES_GET, ProfileContent.serializer(), idParams(id))

    override suspend fun putProfile(id: String, name: String, content: String): ProfileInfo {
        require(id.isEmpty() || ContractPatterns.PROFILE_ID.matches(id)) { "invalid profile id" }
        require(name.isNotBlank() && name.length <= ContractPatterns.MAX_PROFILE_NAME_LENGTH) { "invalid profile name" }
        requireProfileSize(content)
        return call(
            RpcMethods.PROFILES_PUT,
            ProfileInfo.serializer(),
            params(ProfilePutParams.serializer(), ProfilePutParams(id = id, name = name, content = content)),
        )
    }

    override suspend fun deleteProfile(id: String) {
        call(RpcMethods.PROFILES_DELETE, Ok.serializer(), idParams(id))
    }

    override suspend fun activateProfile(id: String): DaemonStatus =
        call(RpcMethods.PROFILES_ACTIVATE, DaemonStatus.serializer(), idParams(id))

    override suspend fun validateProfile(content: String): ValidationResult {
        requireProfileSize(content)
        return call(
            RpcMethods.PROFILES_VALIDATE,
            ValidationResult.serializer(),
            params(ValidateParams.serializer(), ValidateParams(content)),
        )
    }

    override suspend fun installedPackages(): List<InstalledPackage> =
        call(RpcMethods.APPS_LIST, PackageList.serializer()).packages

    override suspend fun networkSnapshot(): NetworkSnapshot =
        call(RpcMethods.NETWORK_SNAPSHOT, NetworkSnapshot.serializer())

    override suspend fun reportNetwork(report: NetworkReport) {
        call(RpcMethods.NETWORK_REPORT, Ok.serializer(), params(NetworkReport.serializer(), report))
    }

    override suspend fun guardStatus(): GuardStatus = call(RpcMethods.GUARD_STATUS, GuardStatus.serializer())

    override suspend fun flushDns() {
        call(RpcMethods.DNS_FLUSH, Ok.serializer())
    }

    override suspend fun closeAllConnections() {
        call(RpcMethods.CONNECTIONS_CLOSE_ALL, Ok.serializer())
    }

    override suspend fun tailLogs(source: LogSource, limit: Int): List<LogLine> {
        require(limit in 1..ContractPatterns.MAX_LOGS_TAIL) { "limit must be 1..${ContractPatterns.MAX_LOGS_TAIL}" }
        return call(
            RpcMethods.LOGS_TAIL,
            LogsTailResult.serializer(),
            params(LogsTailParams.serializer(), LogsTailParams(source = source, limit = limit)),
        ).lines
    }

    override suspend fun citrusCredentials(): CitrusCredentials =
        call(RpcMethods.CITRUS_CREDENTIALS, CitrusCredentials.serializer())

    override suspend fun updateCore(target: CoreUpdateTarget, channel: CoreUpdateChannel): CoreUpdateResult = call(
        RpcMethods.CORE_UPDATE,
        CoreUpdateResult.serializer(),
        params(CoreUpdateParams.serializer(), CoreUpdateParams(target = target, channel = channel)),
    )

    override suspend fun setAgeKey(key: String): Boolean {
        require(key.isEmpty() || ContractPatterns.AGE_SECRET_KEY.matches(key)) { "invalid age secret key" }
        return call(
            RpcMethods.SECRETS_SET_AGE_KEY,
            AgeKeyResult.serializer(),
            params(AgeKeyParams.serializer(), AgeKeyParams(key)),
        ).configured
    }

    /** A 401 means the daemon forgot the token (restart, expiry): one fresh handshake, then give up. */
    private suspend fun <T> call(method: String, result: KSerializer<T>, params: JsonElement? = null): T = withContext(dispatchers.io) {
        val grant = session.grantForCall()
        try {
            attempt(grant, method, params, result)
        } catch (e: RpcUnauthorizedException) {
            session.invalidate(grant)
            val fresh = session.grantForCall()
            try {
                attempt(fresh, method, params, result)
            } catch (again: RpcUnauthorizedException) {
                session.fail(fresh, TOKEN_REJECTED)
                throw SatsumaException.Rpc(RpcErrorCodes.UNAUTHORIZED, TOKEN_REJECTED, null)
            }
        }
    }

    private suspend fun <T> attempt(grant: AuthGrant, method: String, params: JsonElement?, result: KSerializer<T>): T =
        try {
            transport.call(grant, method, params, result)
        } catch (e: DaemonNotListeningException) {
            session.invalidate(grant)
            throw SatsumaException.Transport(e.message.orEmpty(), e)
        }

    private fun <P> params(serializer: KSerializer<P>, value: P): JsonElement = json.encodeToJsonElement(serializer, value)

    private fun idParams(id: String): JsonElement {
        require(ContractPatterns.PROFILE_ID.matches(id)) { "invalid profile id" }
        return params(IdParams.serializer(), IdParams(id))
    }

    // Encoding up to 8 MiB is CPU work: it must not run on the caller's (main) thread.
    private suspend fun requireProfileSize(content: String) = withContext(dispatchers.default) {
        require(content.toByteArray(Charsets.UTF_8).size <= ContractPatterns.MAX_PROFILE_BYTES) {
            "profile is larger than ${ContractPatterns.MAX_PROFILE_BYTES} bytes"
        }
    }

    private companion object {
        const val TOKEN_REJECTED = "satsumad rejected a fresh token"
    }
}
