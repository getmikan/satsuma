package org.getmikan.satsuma.feature.automation

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.TrustedWifi
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.ConfirmDialog
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

internal fun LazyListScope.trustedWifiSection(state: AutomationUiState, settings: Settings, actions: AutomationActions) {
    item(key = "trusted_header") {
        SectionHeader(stringResource(R.string.automation_trusted_title), summary = stringResource(R.string.automation_trusted_hint))
    }
    item(key = "trusted_pause") {
        SwitchRow(
            title = stringResource(R.string.automation_pause_title),
            checked = settings.automation.pauseOnTrustedWifi,
            onCheckedChange = actions.onPauseOnTrustedWifi,
            summary = stringResource(R.string.automation_pause_summary),
            enabled = !state.saving,
        )
    }
    item(key = "trusted_current") { CurrentNetworkCard(state, actions.onAddCurrentNetwork) }
    if (settings.trustedWifi.isEmpty()) {
        item(key = "trusted_empty") {
            Text(stringResource(R.string.automation_trusted_empty), Modifier.padding(horizontal = BLOCK_INSET, vertical = BLOCK_SPACING))
        }
    }
    // The index keeps keys unique even if the daemon ever returned the same network twice.
    itemsIndexed(settings.trustedWifi, key = { index, wifi -> "trusted:$index:${wifi.bssid}" }) { _, wifi ->
        TrustedWifiRow(wifi, enabled = !state.saving, actions = actions)
    }
}

@Composable
private fun CurrentNetworkCard(state: AutomationUiState, onAdd: () -> Unit) {
    val wifi = state.currentWifi
    OutlinedCard(Modifier.fillMaxWidth().padding(horizontal = BLOCK_INSET, vertical = BLOCK_SPACING)) {
        Column(Modifier.padding(BLOCK_INSET), verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING)) {
            Text(stringResource(R.string.automation_current_title), style = MaterialTheme.typography.labelLarge)
            if (wifi == null) {
                Text(stringResource(R.string.automation_current_none), style = MaterialTheme.typography.bodyMedium)
            } else {
                Text(wifi.ssid, style = MaterialTheme.typography.titleMedium)
                Text(wifi.bssid, style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle))
            }
            Button(onClick = onAdd, enabled = wifi != null && !state.currentWifiTrusted && !state.saving) {
                Icon(Icons.Filled.Add, contentDescription = null)
                val label = if (state.currentWifiTrusted) R.string.automation_current_trusted else R.string.automation_add_current
                Text(stringResource(label), Modifier.padding(start = BLOCK_SPACING))
            }
        }
    }
}

@Composable
private fun TrustedWifiRow(wifi: TrustedWifi, enabled: Boolean, actions: AutomationActions) {
    var renaming by rememberSaveable { mutableStateOf(false) }
    var removing by rememberSaveable { mutableStateOf(false) }
    ListItem(
        supportingContent = {
            Column {
                if (wifi.label.isNotEmpty()) Text(wifi.ssid)
                Text(wifi.bssid, style = CodeTextStyle)
            }
        },
        trailingContent = { RowButtons(enabled, onRename = { renaming = true }, onRemove = { removing = true }) },
    ) {
        Text(wifi.label.ifEmpty { wifi.ssid })
    }
    if (renaming) {
        LabelDialog(
            initialLabel = wifi.label,
            onConfirm = { label ->
                renaming = false
                actions.onRenameNetwork(wifi, label)
            },
            onDismiss = { renaming = false },
        )
    }
    if (removing) {
        ConfirmDialog(
            title = stringResource(R.string.automation_remove_title, wifi.label.ifEmpty { wifi.ssid }),
            text = stringResource(R.string.automation_remove_text),
            confirmLabel = stringResource(R.string.automation_remove_confirm),
            onConfirm = {
                removing = false
                actions.onRemoveNetwork(wifi)
            },
            onDismiss = { removing = false },
            destructive = true,
        )
    }
}

@Composable
private fun RowButtons(enabled: Boolean, onRename: () -> Unit, onRemove: () -> Unit) {
    Row {
        IconButton(onClick = onRename, enabled = enabled) {
            Icon(Icons.Filled.Edit, contentDescription = stringResource(R.string.automation_rename))
        }
        IconButton(onClick = onRemove, enabled = enabled) {
            Icon(Icons.Filled.Delete, contentDescription = stringResource(R.string.automation_remove))
        }
    }
}
