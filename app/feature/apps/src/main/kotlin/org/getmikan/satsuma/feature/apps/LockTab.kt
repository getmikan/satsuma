package org.getmikan.satsuma.feature.apps

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Wifi
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.LinkRow
import org.getmikan.satsuma.core.ui.component.SwitchRow

@Composable
internal fun LockTab(state: AppsUiState, viewModel: AppsViewModel, onOpenTrustedWifi: (() -> Unit)?) {
    AppList(
        state = state,
        viewModel = viewModel,
        header = { LockHeader(state, viewModel, onOpenTrustedWifi) },
        trailing = { row ->
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (row.locked) {
                    FilterChip(
                        selected = row.trustedHome,
                        onClick = { viewModel.setTrustedHome(row.entry, !row.trustedHome) },
                        label = { Text(stringResource(R.string.apps_lock_home_short)) },
                    )
                }
                val description = stringResource(R.string.apps_lock_app, row.entry.label)
                Switch(
                    checked = row.locked,
                    onCheckedChange = { viewModel.setLocked(row.entry, it) },
                    enabled = state.guard.enabled,
                    modifier = Modifier.semantics { contentDescription = description },
                )
            }
        },
    )
}

@Composable
private fun LockHeader(state: AppsUiState, viewModel: AppsViewModel, onOpenTrustedWifi: (() -> Unit)?) {
    Column {
        SwitchRow(
            title = stringResource(R.string.apps_lock_enabled),
            checked = state.guard.enabled,
            onCheckedChange = viewModel::setGuardEnabled,
            summary = stringResource(R.string.apps_lock_summary),
        )
        if (state.privateDnsBypass) {
            Text(
                stringResource(R.string.apps_lock_private_dns_warning),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier.padding(start = 16.dp, end = 16.dp, bottom = 8.dp),
            )
        }
        Text(
            stringResource(R.string.apps_lock_home_hint),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            modifier = Modifier.padding(horizontal = 16.dp),
        )
        val networks = state.trustedWifi.joinToString { it.label.ifBlank { it.ssid } }
        val summary = if (networks.isEmpty()) stringResource(R.string.apps_trusted_none) else stringResource(R.string.apps_trusted_list, networks)
        if (onOpenTrustedWifi != null) {
            LinkRow(title = stringResource(R.string.apps_trusted_title), summary = summary, icon = Icons.Outlined.Wifi, onClick = onOpenTrustedWifi)
        } else {
            Text(summary, style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(16.dp))
        }
    }
}
