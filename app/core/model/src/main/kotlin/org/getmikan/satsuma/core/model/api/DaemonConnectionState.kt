package org.getmikan.satsuma.core.model.api

import java.time.Instant

/** Where the app stands with satsumad; drives the "no root / no module" screens. */
sealed interface DaemonConnectionState {
    data object Disconnected : DaemonConnectionState

    data object Connecting : DaemonConnectionState

    /** Handshake done; the bearer token stays inside the client. */
    data class Connected(val port: Int, val expiresAt: Instant) : DaemonConnectionState

    /** su is missing or the root manager denied it. */
    data object NoRoot : DaemonConnectionState

    /** /data/adb/satsuma/bin/satsumad is not installed (module missing). */
    data object ModuleMissing : DaemonConnectionState

    /** The module is installed but the daemon does not answer (auth-issue exit code 3). */
    data object DaemonNotRunning : DaemonConnectionState

    data class Failed(val message: String) : DaemonConnectionState
}
