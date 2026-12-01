package org.getmikan.satsuma.core.model.api

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.StateFlow
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateResult
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.GuardStatus
import org.getmikan.satsuma.core.model.InstalledPackage
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.NetworkReport
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.ValidationResult
import org.getmikan.satsuma.core.model.event.DaemonEvent

/**
 * The app's view of satsumad: one suspend function per JSON-RPC method of
 * proto/satsuma/v1/ipc_schema.json (auth.* excepted, those are admin-only).
 *
 * Calls connect on demand (su auth-issue handshake) and throw [SatsumaException]:
 * [SatsumaException.Rpc] for daemon errors, [SatsumaException.Unavailable] without
 * root/module/daemon, [SatsumaException.Transport] for I/O failures.
 */
interface SatsumaDaemonApi {
    val connection: StateFlow<DaemonConnectionState>

    /** Runs the handshake if there is no valid grant; never throws, the outcome is in [connection]. */
    suspend fun connect()

    /** Daemon events; reconnects with backoff while collected. Empty [types] means all types. */
    fun events(types: Set<String> = emptySet()): Flow<DaemonEvent>

    suspend fun status(): DaemonStatus

    suspend fun startProxy(): DaemonStatus

    suspend fun stopProxy(): DaemonStatus

    suspend fun restartProxy(): DaemonStatus

    suspend fun settings(): Settings

    /** Compare-and-swap on [Settings.revision]; a stale revision throws Rpc(CONFLICT). */
    suspend fun updateSettings(settings: Settings): Settings

    suspend fun profiles(): List<ProfileInfo>

    suspend fun profile(id: String): ProfileContent

    /** Empty [id] creates a profile. Invalid content throws Rpc(CONFIG_INVALID) with citrus -t output. */
    suspend fun putProfile(id: String, name: String, content: String): ProfileInfo

    suspend fun deleteProfile(id: String)

    suspend fun activateProfile(id: String): DaemonStatus

    suspend fun validateProfile(content: String): ValidationResult

    suspend fun installedPackages(): List<InstalledPackage>

    suspend fun networkSnapshot(): NetworkSnapshot

    suspend fun reportNetwork(report: NetworkReport)

    suspend fun guardStatus(): GuardStatus

    suspend fun flushDns()

    suspend fun closeAllConnections()

    suspend fun tailLogs(source: LogSource, limit: Int): List<LogLine>

    suspend fun citrusCredentials(): CitrusCredentials

    suspend fun updateCore(target: CoreUpdateTarget, channel: CoreUpdateChannel): CoreUpdateResult

    /** Stores or (with an empty key) removes the age identity; returns whether one is configured. */
    suspend fun setAgeKey(key: String): Boolean
}
