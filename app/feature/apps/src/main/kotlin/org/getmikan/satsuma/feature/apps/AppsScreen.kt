package org.getmikan.satsuma.feature.apps

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.ExperimentalMaterial3Api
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
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AppsScreen(onOpenTrustedWifi: (() -> Unit)?, viewModel: AppsViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    var tab by rememberSaveable { mutableStateOf(AppsTab.SPLIT) }
    val snackbar = remember { SnackbarHostState() }
    NoticeEffect(state.notice, snackbar, viewModel::onNoticeShown)
    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(R.string.apps_title)) }) },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            ConnectionGate(state.connection, viewModel::connect) {
                Column {
                    PrimaryTabRow(selectedTabIndex = tab.ordinal) {
                        Tab(selected = tab == AppsTab.SPLIT, onClick = { tab = AppsTab.SPLIT }, text = { Text(stringResource(R.string.apps_tab_split)) })
                        Tab(selected = tab == AppsTab.LOCK, onClick = { tab = AppsTab.LOCK }, text = { Text(stringResource(R.string.apps_tab_lock)) })
                    }
                    when (tab) {
                        AppsTab.SPLIT -> SplitTab(state, viewModel)
                        AppsTab.LOCK -> LockTab(state, viewModel, onOpenTrustedWifi)
                    }
                }
            }
        }
    }
}
