package org.getmikan.satsuma.feature.telemetry

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.citrus.model.CitrusStreamEvent
import org.getmikan.satsuma.core.citrus.model.ConnectionsSnapshot
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.ui.notice.Notice

/** Live connections, logs, core events and rules; only the visible tab keeps its stream open. */
@OptIn(ExperimentalCoroutinesApi::class)
class TelemetryViewModel(
    private val telemetry: TelemetryRepository,
    private val daemon: DaemonRepository,
) : ViewModel() {
    private val local = MutableStateFlow(TelemetryUiState())
    private val coreRunning = daemon.status.map { it?.citrus?.running == true }.distinctUntilChanged()
    private val tab = local.map { it.tab }.distinctUntilChanged()

    private val connections: Flow<ConnectionsSnapshot?> = combine(tab, coreRunning) { tab, running -> tab == TelemetryTab.CONNECTIONS && running }
        .distinctUntilChanged()
        .flatMapLatest { active -> if (active) telemetry.connections().map<ConnectionsSnapshot, ConnectionsSnapshot?> { it }.onStart { emit(null) } else flowOf(null) }

    private val logs: Flow<List<LogEntry>> = combine(tab, local.map { it.logFilter }.distinctUntilChanged()) { tab, filter -> filter.takeIf { tab == TelemetryTab.LOGS } }
        .distinctUntilChanged()
        .flatMapLatest { filter -> if (filter == null) flowOf(emptyList()) else logStream(filter) }

    private val events: Flow<List<CitrusStreamEvent>> = combine(tab, coreRunning) { tab, running -> tab == TelemetryTab.EVENTS && running }
        .distinctUntilChanged()
        .flatMapLatest { active ->
            if (!active) flowOf(emptyList()) else telemetry.citrusEvents().scan(emptyList()) { newest, event -> (listOf(event) + newest).take(MAX_EVENTS) }
        }

    val state: StateFlow<TelemetryUiState> = combine(
        combine(daemon.connection, coreRunning) { connection, running -> connection to running },
        connections,
        logs,
        events,
        local,
    ) { (connection, running), connections, logs, events, local ->
        local.copy(connection = connection, coreRunning = running, connections = connections, logs = logs, events = events)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), TelemetryUiState())

    fun connect() = daemon.connect()

    fun selectTab(selected: TelemetryTab) {
        local.update { it.copy(tab = selected) }
        if (selected == TelemetryTab.RULES) loadRules()
    }

    fun setLogSource(source: LogSource) = local.update { it.copy(logFilter = it.logFilter.copy(source = source)) }

    fun setLogLevel(level: LogLevel) = local.update { it.copy(logFilter = it.logFilter.copy(minimum = level)) }

    fun closeConnection(id: String) {
        viewModelScope.launch { attempt(::fail) { telemetry.closeConnection(id) } }
    }

    fun closeAllConnections() {
        viewModelScope.launch {
            attempt(::fail) { telemetry.closeAllConnections() } ?: return@launch
            local.update { it.copy(notice = Notice.Done(R.string.telemetry_connections_closed)) }
        }
    }

    fun loadRules() {
        local.update { it.copy(rules = LoadState.Loading) }
        viewModelScope.launch {
            val rules = attempt(onFailure = { error -> local.update { it.copy(rules = LoadState.Failed(error)) } }) { telemetry.rules() }
                ?: return@launch
            val version = attempt(::fail) { telemetry.coreVersion() }
            local.update { it.copy(rules = LoadState.Ready(rules), coreVersion = version ?: it.coreVersion) }
        }
    }

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    /** The recent tail first, then live lines; at most [MAX_LOG_LINES] kept. */
    private fun logStream(filter: LogFilter): Flow<List<LogEntry>> = flow {
        val recent = attempt(::fail) { telemetry.recentLogs(filter.source, RECENT_LOG_LINES) }.orEmpty().map(LogEntry::of)
        val live = when (filter.source) {
            LogSource.DAEMON -> telemetry.daemonLogs().map(LogEntry::of)
            LogSource.CITRUS -> telemetry.citrusLogs(filter.citrusLevel).map(LogEntry::of)
        }
        emitAll(live.filter(filter::accepts).scan(recent.filter(filter::accepts)) { lines, line -> (lines + line).takeLast(MAX_LOG_LINES) })
    }

    private fun fail(error: AppError) = local.update { it.copy(notice = Notice.Failure(error)) }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
        const val RECENT_LOG_LINES = 200
        const val MAX_LOG_LINES = 500
        const val MAX_EVENTS = 200
    }
}
