package org.getmikan.satsuma.feature.dashboard

import org.getmikan.satsuma.core.citrus.model.CitrusMemory
import org.getmikan.satsuma.core.citrus.model.CitrusTraffic
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class DashboardUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    /** Null until the first status arrives: the screen shows its skeleton. */
    val status: DaemonStatus? = null,
    val traffic: List<CitrusTraffic> = emptyList(),
    val memory: List<CitrusMemory> = emptyList(),
    val pending: DashboardAction? = null,
    val notice: Notice? = null,
) {
    /** The proxy is on in some form: the power button stops it. */
    val proxyOn: Boolean get() = status?.state in ACTIVE_STATES

    companion object {
        val ACTIVE_STATES = setOf(
            DaemonState.STARTING,
            DaemonState.RUNNING,
            DaemonState.RESTARTING,
            DaemonState.PAUSED,
            DaemonState.FAILSAFE,
        )
    }
}
