package org.getmikan.satsuma.feature.dashboard

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.getmikan.satsuma.core.ui.notice.Notice

@OptIn(ExperimentalCoroutinesApi::class)
class DashboardViewModel(
    private val daemon: DaemonRepository,
    telemetry: TelemetryRepository,
) : ViewModel() {
    private data class LocalState(val pending: DashboardAction? = null, val notice: Notice? = null)

    private val local = MutableStateFlow(LocalState())

    // The core streams exist only while Citrus runs; otherwise the charts are empty.
    private val coreRunning = daemon.status.map { it?.citrus?.running == true }.distinctUntilChanged()
    private val traffic = coreRunning.flatMapLatest { running -> if (running) telemetry.trafficHistory() else flowOf(emptyList()) }
    private val memory = coreRunning.flatMapLatest { running -> if (running) telemetry.memoryHistory() else flowOf(emptyList()) }

    val state: StateFlow<DashboardUiState> = combine(daemon.connection, daemon.status, traffic, memory, local) { connection, status, traffic, memory, local ->
        DashboardUiState(connection, status, traffic, memory, local.pending, local.notice)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), DashboardUiState())

    fun connect() = daemon.connect()

    fun toggleProxy() {
        if (state.value.proxyOn) perform(DashboardAction.STOP) { daemon.stop() } else perform(DashboardAction.START) { daemon.start() }
    }

    fun restart() = perform(DashboardAction.RESTART) { daemon.restart() }

    fun flushDns() = perform(DashboardAction.FLUSH_DNS, Notice.Done(R.string.dashboard_dns_flushed)) { daemon.flushDns() }

    fun closeConnections() =
        perform(DashboardAction.CLOSE_CONNECTIONS, Notice.Done(R.string.dashboard_connections_closed)) { daemon.closeAllConnections() }

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    private fun perform(action: DashboardAction, done: Notice? = null, block: suspend () -> Unit) {
        if (local.value.pending != null) return
        local.update { it.copy(pending = action) }
        viewModelScope.launch {
            val succeeded = attempt(onFailure = { error -> local.update { it.copy(notice = Notice.Failure(error)) } }) { block() } != null
            local.update { it.copy(pending = null, notice = if (succeeded && done != null) done else it.notice) }
        }
    }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}
