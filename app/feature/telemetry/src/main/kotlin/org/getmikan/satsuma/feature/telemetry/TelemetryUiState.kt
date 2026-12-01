package org.getmikan.satsuma.feature.telemetry

import org.getmikan.satsuma.core.citrus.model.CitrusRule
import org.getmikan.satsuma.core.citrus.model.CitrusStreamEvent
import org.getmikan.satsuma.core.citrus.model.CitrusVersion
import org.getmikan.satsuma.core.citrus.model.ConnectionsSnapshot
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class TelemetryUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    val coreRunning: Boolean = false,
    val tab: TelemetryTab = TelemetryTab.CONNECTIONS,
    /** Null until the first snapshot of the connections stream. */
    val connections: ConnectionsSnapshot? = null,
    val logFilter: LogFilter = LogFilter(),
    val logs: List<LogEntry> = emptyList(),
    /** Newest first. */
    val events: List<CitrusStreamEvent> = emptyList(),
    val rules: LoadState<List<CitrusRule>> = LoadState.Loading,
    val coreVersion: CitrusVersion? = null,
    val notice: Notice? = null,
)
