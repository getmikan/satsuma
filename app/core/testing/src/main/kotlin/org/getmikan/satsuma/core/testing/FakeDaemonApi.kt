package org.getmikan.satsuma.core.testing

import java.time.Instant
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateResult
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.GuardStatus
import org.getmikan.satsuma.core.model.InstalledPackage
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.NetworkReport
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ProfileRef
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.ValidationResult
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcErrorData

/**
 * An in-memory satsumad. Every call is recorded by method name in [calls] and throws what
 * [failures] holds for that name; the answers come from the fields. As in the daemon, settings
 * are compare-and-swap on the revision, and a profile id must exist to be read, replaced,
 * activated or deleted (-32030 otherwise).
 */
class FakeDaemonApi : SatsumaDaemonApi {
    override val connection = MutableStateFlow<DaemonConnectionState>(DaemonConnectionState.Connected(PORT, Instant.MAX))

    /** What [events] delivers, whatever types were asked for. */
    val eventFlow = MutableSharedFlow<DaemonEvent>(extraBufferCapacity = EVENT_BUFFER)
    val calls: MutableList<String> = CopyOnWriteArrayList()
    val failures: MutableMap<String, Exception> = ConcurrentHashMap()

    /** Holds proxy start, stop, restart and profile activation until it is completed. */
    var gate: CompletableDeferred<Unit>? = null

    var status = DaemonStatus()
    var settings = Settings()

    /** Every settings update that passed the revision check, as it was sent. */
    val writtenSettings: MutableList<Settings> = CopyOnWriteArrayList()

    /** Runs before the revision check of an update: change [settings] or throw to script a race. */
    var beforeSettingsUpdate: (Settings) -> Unit = {}

    val profiles = linkedMapOf<String, ProfileContent>()
    var validation = ValidationResult(ok = true)
    var packages = emptyList<InstalledPackage>()
    var snapshot = NetworkSnapshot()
    var logs = emptyList<LogLine>()
    var credentials = CitrusCredentials()

    /** Handed out before [credentials], one per call; the last one stays, as a rotated controller secret does. */
    val nextCredentials = ArrayDeque<CitrusCredentials>()
    private var createdProfiles = 0

    private fun record(method: String) {
        calls += method
        failures[method]?.let { throw it }
    }

    override suspend fun connect() = record("connect")

    override fun events(types: Set<String>): Flow<DaemonEvent> = eventFlow

    override suspend fun status(): DaemonStatus {
        record("status")
        return status
    }

    override suspend fun startProxy(): DaemonStatus = proxyCall("start") { it.copy(state = DaemonState.RUNNING) }

    override suspend fun stopProxy(): DaemonStatus = proxyCall("stop") { it.copy(state = DaemonState.STOPPED) }

    override suspend fun restartProxy(): DaemonStatus = proxyCall("restart") { it.copy(state = DaemonState.RUNNING) }

    override suspend fun activateProfile(id: String): DaemonStatus = proxyCall("activateProfile") { current ->
        val info = existing(id).info
        profiles.replaceAll { _, profile -> profile.copy(info = profile.info.copy(active = profile.info.id == id)) }
        current.copy(activeProfile = ProfileRef(id = info.id, name = info.name))
    }

    private suspend fun proxyCall(method: String, next: (DaemonStatus) -> DaemonStatus): DaemonStatus {
        record(method)
        gate?.await()
        status = next(status)
        return status
    }

    override suspend fun settings(): Settings {
        record("settings")
        return settings
    }

    override suspend fun updateSettings(settings: Settings): Settings {
        record("updateSettings")
        beforeSettingsUpdate(settings)
        val current = this.settings
        if (settings.revision != current.revision) {
            throw SatsumaException.Rpc(RpcErrorCodes.CONFLICT, "conflict", RpcErrorData(revision = current.revision))
        }
        writtenSettings += settings
        this.settings = settings.copy(revision = settings.revision + 1)
        return this.settings
    }

    override suspend fun profiles(): List<ProfileInfo> {
        record("profiles")
        return profiles.values.map { it.info }
    }

    override suspend fun profile(id: String): ProfileContent {
        record("profile")
        return existing(id)
    }

    override suspend fun putProfile(id: String, name: String, content: String): ProfileInfo {
        record("putProfile")
        val previous = if (id.isEmpty()) null else existing(id).info
        val info = ProfileInfo(
            id = previous?.id ?: "profile-${++createdProfiles}",
            name = name,
            sizeBytes = content.toByteArray(Charsets.UTF_8).size.toLong(),
            active = previous?.active ?: false,
        )
        profiles[info.id] = ProfileContent(info, content)
        return info
    }

    override suspend fun deleteProfile(id: String) {
        record("deleteProfile")
        existing(id)
        profiles.remove(id)
    }

    private fun existing(id: String): ProfileContent =
        profiles[id] ?: throw SatsumaException.Rpc(RpcErrorCodes.NOT_FOUND, "not_found", null)

    override suspend fun validateProfile(content: String): ValidationResult {
        record("validateProfile")
        return validation
    }

    override suspend fun installedPackages(): List<InstalledPackage> {
        record("installedPackages")
        return packages
    }

    override suspend fun networkSnapshot(): NetworkSnapshot {
        record("networkSnapshot")
        return snapshot
    }

    override suspend fun reportNetwork(report: NetworkReport) = record("reportNetwork")

    override suspend fun guardStatus(): GuardStatus {
        record("guardStatus")
        return status.guard
    }

    override suspend fun flushDns() = record("flushDns")

    override suspend fun closeAllConnections() = record("closeAllConnections")

    override suspend fun tailLogs(source: LogSource, limit: Int): List<LogLine> {
        record("tailLogs")
        return logs.filter { it.source == source }.takeLast(limit)
    }

    override suspend fun citrusCredentials(): CitrusCredentials {
        record("citrusCredentials")
        nextCredentials.removeFirstOrNull()?.let { credentials = it }
        return credentials
    }

    override suspend fun updateCore(target: CoreUpdateTarget, channel: CoreUpdateChannel): CoreUpdateResult {
        record("updateCore")
        return CoreUpdateResult(started = true)
    }

    /** Like the daemon, the status tells from now on whether a key is stored. */
    override suspend fun setAgeKey(key: String): Boolean {
        record("setAgeKey")
        val configured = key.isNotEmpty()
        status = status.copy(daemon = status.daemon.copy(ageKeyConfigured = configured))
        return configured
    }

    private companion object {
        const val PORT = SatsumaContract.DEFAULT_APP_PORT
        const val EVENT_BUFFER = 16
    }
}
