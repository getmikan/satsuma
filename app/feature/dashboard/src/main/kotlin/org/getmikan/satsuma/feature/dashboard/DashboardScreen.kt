package org.getmikan.satsuma.feature.dashboard

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

@Composable
fun DashboardScreen(viewModel: DashboardViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    DashboardContent(
        state = state,
        actions = DashboardActions(
            onConnect = viewModel::connect,
            onToggleProxy = viewModel::toggleProxy,
            onRestart = viewModel::restart,
            onFlushDns = viewModel::flushDns,
            onCloseConnections = viewModel::closeConnections,
            onNoticeShown = viewModel::onNoticeShown,
        ),
    )
}

/** What the dashboard can ask its view model to do. */
internal class DashboardActions(
    val onConnect: () -> Unit,
    val onToggleProxy: () -> Unit,
    val onRestart: () -> Unit,
    val onFlushDns: () -> Unit,
    val onCloseConnections: () -> Unit,
    val onNoticeShown: () -> Unit,
)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun DashboardContent(state: DashboardUiState, actions: DashboardActions) {
    val snackbar = remember { SnackbarHostState() }
    NoticeEffect(state.notice, snackbar, actions.onNoticeShown)
    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(R.string.dashboard_title)) }) },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            ConnectionGate(state.connection, actions.onConnect) {
                val status = state.status
                if (status == null) SkeletonList() else DashboardCards(state, status, actions)
            }
        }
    }
}

@Composable
private fun DashboardCards(state: DashboardUiState, status: DaemonStatus, actions: DashboardActions) {
    LazyColumn(contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item { PowerCard(status, state.proxyOn, state.pending, actions.onToggleProxy) }
        item { QuickActions(state.pending, actions) }
        item { TrafficCard(status.citrus.running, state.traffic, state.memory) }
        item { LockCard(status.guard) }
        item { CoreCard(status) }
    }
}
