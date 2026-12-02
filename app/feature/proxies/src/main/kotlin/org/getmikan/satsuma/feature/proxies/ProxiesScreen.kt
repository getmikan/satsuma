package org.getmikan.satsuma.feature.proxies

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Hub
import androidx.compose.material.icons.outlined.PowerOff
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.proxies.ProxyOverview
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.component.EmptyState
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ProxiesScreen(viewModel: ProxiesViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var showProviders by rememberSaveable { mutableStateOf(false) }
    NoticeEffect(state.notice, snackbar, viewModel::onNoticeShown)
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.proxies_title)) },
                actions = {
                    ProxiesActions(state, viewModel, onOpenProviders = {
                        showProviders = true
                        viewModel.loadProviders()
                    })
                },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            ConnectionGate(state.connection, viewModel::connect) { ProxiesBody(state, viewModel) }
        }
    }
    if (showProviders) ProvidersSheet(state, viewModel, onDismiss = { showProviders = false })
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ProxiesBody(state: ProxiesUiState, viewModel: ProxiesViewModel) {
    if (!state.coreRunning && state.activeProfileName == null) {
        EmptyState(
            icon = Icons.Outlined.PowerOff,
            title = stringResource(R.string.proxies_no_profile_title),
            body = stringResource(R.string.proxies_no_profile_body),
        )
        return
    }
    when (val overview = state.overview) {
        LoadState.Loading -> SkeletonList()
        is LoadState.Failed -> ErrorState(overview.error, viewModel::refresh)
        is LoadState.Ready -> PullToRefreshBox(isRefreshing = state.refreshing, onRefresh = viewModel::refresh) { Groups(state, overview.value, viewModel) }
    }
}

@Composable
private fun Groups(state: ProxiesUiState, overview: ProxyOverview, viewModel: ProxiesViewModel) {
    val groups = GroupPresentation.visible(overview.groups, state.query, state.sortOrder, state.testedDelays)
    LazyColumn(contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (!state.coreRunning) {
            item(key = STOPPED_KEY) { CoreStoppedNotice(state.activeProfileName.orEmpty()) }
        }
        item(key = SEARCH_KEY) {
            OutlinedTextField(
                value = state.query,
                onValueChange = viewModel::setQuery,
                singleLine = true,
                leadingIcon = { Icon(Icons.Outlined.Search, contentDescription = null) },
                placeholder = { Text(stringResource(R.string.proxies_search)) },
                modifier = Modifier.fillMaxWidth(),
            )
        }
        if (groups.isEmpty()) {
            item(key = EMPTY_KEY) {
                EmptyState(icon = Icons.Outlined.Hub, title = stringResource(R.string.proxies_empty_title), body = stringResource(R.string.proxies_empty_body))
            }
        }
        items(groups, key = { it.name }) { group ->
            GroupCard(
                group = group,
                busy = group.name in state.busyGroups,
                health = state.chainHealth[group.name],
                onSelect = { node -> viewModel.select(group, node) },
                onTest = if (state.coreRunning) ({ viewModel.testGroup(group) }) else null,
            )
        }
    }
}

/** The groups below come from the profile: what a stopped core cannot do is said here once. */
@Composable
private fun CoreStoppedNotice(profile: String) {
    Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)) {
        Row(Modifier.padding(16.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Icon(Icons.Outlined.PowerOff, contentDescription = null)
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(stringResource(R.string.proxies_core_stopped_title), style = MaterialTheme.typography.titleSmall)
                Text(stringResource(R.string.proxies_core_stopped_body, profile), style = MaterialTheme.typography.bodySmall)
            }
        }
    }
}

private const val STOPPED_KEY = "stopped"
private const val SEARCH_KEY = "search"
private const val EMPTY_KEY = "empty"
