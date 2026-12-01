package org.getmikan.satsuma.feature.proxies

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.proxies.ProviderSummary
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.format.formatBytes

/** Proxy providers of the profile that can be fetched again or health-checked. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ProvidersSheet(state: ProxiesUiState, viewModel: ProxiesViewModel, onDismiss: () -> Unit) {
    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(Modifier.navigationBarsPadding()) {
            Text(stringResource(R.string.proxies_providers), style = MaterialTheme.typography.titleLarge, modifier = Modifier.padding(horizontal = 16.dp))
            when (val providers = state.providers) {
                null, LoadState.Loading -> SkeletonList(rows = 3)
                is LoadState.Failed -> ErrorState(providers.error, viewModel::loadProviders)
                is LoadState.Ready -> ProviderList(providers.value, state.busyProviders, viewModel)
            }
        }
    }
}

@Composable
private fun ProviderList(providers: List<ProviderSummary>, busy: Set<String>, viewModel: ProxiesViewModel) {
    if (providers.isEmpty()) {
        Text(stringResource(R.string.proxies_providers_none), modifier = Modifier.padding(16.dp))
        return
    }
    LazyColumn {
        items(providers, key = { it.name }) { provider ->
            ListItem(
                supportingContent = { Text(providerLine(provider)) },
                trailingContent = {
                    Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                        TextButton(onClick = { viewModel.healthCheckProvider(provider.name) }, enabled = provider.name !in busy) {
                            Text(stringResource(R.string.proxies_provider_check))
                        }
                        FilledTonalButton(onClick = { viewModel.updateProvider(provider.name) }, enabled = provider.name !in busy) {
                            Text(stringResource(R.string.proxies_provider_update))
                        }
                    }
                },
            ) {
                Text(provider.name)
            }
        }
    }
}

@Composable
private fun providerLine(provider: ProviderSummary): String {
    val count = pluralStringResource(R.plurals.proxies_provider_count, provider.proxyCount, provider.proxyCount)
    val info = provider.subscription ?: return count
    val used = formatBytes(info.upload + info.download)
    return if (info.total > 0) stringResource(R.string.proxies_provider_quota, count, used, formatBytes(info.total)) else count
}
