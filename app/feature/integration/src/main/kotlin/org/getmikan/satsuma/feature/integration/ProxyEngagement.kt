package org.getmikan.satsuma.feature.integration

import org.getmikan.satsuma.core.model.DaemonState

/**
 * Whether the user has the proxy switched on: paused (trusted Wi-Fi) and fail-safe still count,
 * so a toggle from those states stops it instead of starting it a second time.
 */
internal fun DaemonState.proxyEngaged(): Boolean = when (this) {
    DaemonState.RUNNING,
    DaemonState.STARTING,
    DaemonState.RESTARTING,
    DaemonState.PAUSED,
    DaemonState.FAILSAFE,
    -> true
    DaemonState.STOPPED,
    DaemonState.STOPPING,
    -> false
}

/** The state as the IPC contract spells it (running, failsafe, ...). */
internal fun DaemonState.wireName(): String = DaemonState.serializer().descriptor.getElementName(ordinal)
