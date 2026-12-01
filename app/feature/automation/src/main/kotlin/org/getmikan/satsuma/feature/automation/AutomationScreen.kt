package org.getmikan.satsuma.feature.automation

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.LinearProgressIndicator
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
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.BackButton
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

private val BOTTOM_PADDING = 24.dp

@Composable
fun AutomationScreen(onBack: () -> Unit, viewModel: AutomationViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    AutomationContent(
        state = state,
        onBack = onBack,
        onConnect = viewModel::connect,
        onNoticeShown = viewModel::onNoticeShown,
        actions = AutomationActions(
            onAddCurrentNetwork = viewModel::addCurrentNetwork,
            onRemoveNetwork = viewModel::removeTrustedWifi,
            onRenameNetwork = viewModel::renameTrustedWifi,
            onPauseOnTrustedWifi = viewModel::setPauseOnTrustedWifi,
            onHotspotPolicy = viewModel::setHotspotPolicy,
            onRejectDot853 = viewModel::setRejectDot853,
        ),
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AutomationContent(
    state: AutomationUiState,
    onBack: () -> Unit,
    onConnect: () -> Unit,
    onNoticeShown: () -> Unit,
    actions: AutomationActions,
) {
    val snackbar = remember { SnackbarHostState() }
    NoticeEffect(state.notice, snackbar, onNoticeShown)
    Scaffold(
        topBar = {
            TopAppBar(title = { Text(stringResource(R.string.automation_title)) }, navigationIcon = { BackButton(onBack) })
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Column(Modifier.fillMaxSize().padding(padding)) {
            if (state.saving) LinearProgressIndicator(Modifier.fillMaxWidth())
            ConnectionGate(state.connection, onConnect) {
                val settings = state.settings
                if (settings == null) SkeletonList() else ReadyBody(state, settings, actions)
            }
        }
    }
}

@Composable
private fun ReadyBody(state: AutomationUiState, settings: Settings, actions: AutomationActions) {
    LazyColumn(contentPadding = PaddingValues(bottom = BOTTOM_PADDING)) {
        trustedWifiSection(state, settings, actions)
        hotspotSection(state, settings, actions)
        privateDnsSection(state, settings, actions)
    }
}
