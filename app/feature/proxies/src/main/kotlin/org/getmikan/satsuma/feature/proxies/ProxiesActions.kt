package org.getmikan.satsuma.feature.proxies

import androidx.compose.foundation.layout.Box
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Sort
import androidx.compose.material.icons.outlined.CloudSync
import androidx.compose.material.icons.outlined.Route
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.datastore.ProxySortOrder

/** Top bar actions: tunnel mode, node order, providers. */
@Composable
internal fun ProxiesActions(state: ProxiesUiState, viewModel: ProxiesViewModel, onOpenProviders: () -> Unit) {
    // The tunnel mode is the running core's; a stopped core takes the profile's.
    val mode = (state.overview as? LoadState.Ready)?.value?.mode?.takeIf { state.coreRunning }
    if (mode != null) {
        OptionMenu(
            icon = { Icon(Icons.Outlined.Route, stringResource(R.string.proxies_mode)) },
            options = CitrusMode.entries,
            selected = mode,
            label = { stringResource(it.labelRes()) },
            onSelect = viewModel::setMode,
        )
    }
    OptionMenu(
        icon = { Icon(Icons.AutoMirrored.Outlined.Sort, stringResource(R.string.proxies_sort)) },
        options = ProxySortOrder.entries,
        selected = state.sortOrder,
        label = { stringResource(it.labelRes()) },
        onSelect = viewModel::setSortOrder,
    )
    IconButton(onClick = onOpenProviders, enabled = state.coreRunning) { Icon(Icons.Outlined.CloudSync, stringResource(R.string.proxies_providers)) }
}

@Composable
private fun <T> OptionMenu(
    icon: @Composable () -> Unit,
    options: List<T>,
    selected: T,
    label: @Composable (T) -> String,
    onSelect: (T) -> Unit,
) {
    var open by remember { mutableStateOf(false) }
    Box {
        IconButton(onClick = { open = true }, content = icon)
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            options.forEach { option ->
                DropdownMenuItem(
                    text = { Text(label(option)) },
                    leadingIcon = { RadioButton(selected = option == selected, onClick = null) },
                    onClick = {
                        open = false
                        onSelect(option)
                    },
                )
            }
        }
    }
}

private fun CitrusMode.labelRes(): Int = when (this) {
    CitrusMode.RULE -> R.string.proxies_mode_rule
    CitrusMode.GLOBAL -> R.string.proxies_mode_global
    CitrusMode.DIRECT -> R.string.proxies_mode_direct
}

private fun ProxySortOrder.labelRes(): Int = when (this) {
    ProxySortOrder.PROFILE -> R.string.proxies_sort_profile
    ProxySortOrder.DELAY -> R.string.proxies_sort_delay
    ProxySortOrder.NAME -> R.string.proxies_sort_name
}
