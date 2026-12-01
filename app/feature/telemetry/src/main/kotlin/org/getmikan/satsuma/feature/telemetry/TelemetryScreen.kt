package org.getmikan.satsuma.feature.telemetry

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.LinkOff
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.PrimaryTabRow
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.ui.component.ConfirmDialog
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TelemetryScreen(viewModel: TelemetryViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var confirmCloseAll by rememberSaveable { mutableStateOf(false) }
    NoticeEffect(state.notice, snackbar, viewModel::onNoticeShown)
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.telemetry_title)) },
                actions = {
                    if (state.tab == TelemetryTab.CONNECTIONS && state.coreRunning) {
                        IconButton(onClick = { confirmCloseAll = true }) { Icon(Icons.Outlined.LinkOff, stringResource(R.string.telemetry_close_all)) }
                    }
                },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            ConnectionGate(state.connection, viewModel::connect) {
                Column {
                    TabRow(state.tab, viewModel::selectTab)
                    when (state.tab) {
                        TelemetryTab.CONNECTIONS -> ConnectionsTab(state, viewModel::closeConnection)
                        TelemetryTab.LOGS -> LogsTab(state, viewModel)
                        TelemetryTab.EVENTS -> EventsTab(state)
                        TelemetryTab.RULES -> RulesTab(state, viewModel::loadRules)
                    }
                }
            }
        }
    }
    if (confirmCloseAll) {
        ConfirmDialog(
            title = stringResource(R.string.telemetry_close_all_title),
            text = stringResource(R.string.telemetry_close_all_text),
            confirmLabel = stringResource(R.string.telemetry_close_all),
            onConfirm = {
                confirmCloseAll = false
                viewModel.closeAllConnections()
            },
            onDismiss = { confirmCloseAll = false },
        )
    }
}

@Composable
private fun TabRow(selected: TelemetryTab, onSelect: (TelemetryTab) -> Unit) {
    PrimaryTabRow(selectedTabIndex = selected.ordinal) {
        TelemetryTab.entries.forEach { tab ->
            Tab(
                selected = tab == selected,
                onClick = { onSelect(tab) },
                text = { Text(stringResource(tab.labelRes()), maxLines = 1, overflow = TextOverflow.Ellipsis) },
            )
        }
    }
}

private fun TelemetryTab.labelRes(): Int = when (this) {
    TelemetryTab.CONNECTIONS -> R.string.telemetry_tab_connections
    TelemetryTab.LOGS -> R.string.telemetry_tab_logs
    TelemetryTab.EVENTS -> R.string.telemetry_tab_events
    TelemetryTab.RULES -> R.string.telemetry_tab_rules
}
