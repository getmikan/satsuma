package org.getmikan.satsuma.feature.integration

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ContentCopy
import androidx.compose.material.icons.filled.Visibility
import androidx.compose.material.icons.filled.VisibilityOff
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.ConfirmDialog
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

/** Fixed length, so the mask does not even hint at the secret. */
private const val SECRET_MASK = "••••••••••••"

internal fun LazyListScope.intentApiSection(state: IntegrationUiState, actions: IntegrationActions) {
    item(key = "api_header") {
        SectionHeader(stringResource(R.string.integration_api_title), summary = stringResource(R.string.integration_api_hint))
    }
    item(key = "api_switch") {
        SwitchRow(
            title = stringResource(R.string.integration_api_switch),
            checked = state.intentApiEnabled,
            onCheckedChange = actions.onIntentApiEnabled,
            summary = stringResource(R.string.integration_api_switch_summary),
            enabled = !state.busy,
        )
    }
    if (state.intentApiEnabled) {
        item(key = "api_secret") { SecretBlock(state, actions) }
    }
}

@Composable
private fun SecretBlock(state: IntegrationUiState, actions: IntegrationActions) {
    var confirmRegenerate by rememberSaveable { mutableStateOf(false) }
    Column(Modifier.padding(horizontal = BLOCK_INSET), verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING)) {
        Text(stringResource(R.string.integration_secret_title), style = MaterialTheme.typography.titleMedium)
        Text(
            stringResource(R.string.integration_secret_hint),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        SecretValueRow(state, actions)
        TextButton(onClick = { confirmRegenerate = true }, enabled = !state.busy) {
            Text(stringResource(R.string.integration_secret_regenerate))
        }
    }
    if (confirmRegenerate) {
        ConfirmDialog(
            title = stringResource(R.string.integration_secret_regenerate_title),
            text = stringResource(R.string.integration_secret_regenerate_text),
            confirmLabel = stringResource(R.string.integration_secret_regenerate_confirm),
            onConfirm = {
                confirmRegenerate = false
                actions.onRegenerateSecret()
            },
            onDismiss = { confirmRegenerate = false },
            destructive = true,
        )
    }
}

@Composable
private fun SecretValueRow(state: IntegrationUiState, actions: IntegrationActions) {
    val shown = state.secretVisible && state.secret != null
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Text(
            text = if (shown) state.secret.orEmpty() else SECRET_MASK,
            modifier = Modifier.weight(1f),
            style = MaterialTheme.typography.bodyMedium.merge(CodeTextStyle),
        )
        IconButton(onClick = { actions.onSecretVisible(!state.secretVisible) }) {
            Icon(
                imageVector = if (state.secretVisible) Icons.Filled.VisibilityOff else Icons.Filled.Visibility,
                contentDescription = stringResource(
                    if (state.secretVisible) R.string.integration_secret_hide else R.string.integration_secret_show,
                ),
            )
        }
        IconButton(onClick = actions.onCopySecret, enabled = state.secret != null) {
            Icon(Icons.Filled.ContentCopy, contentDescription = stringResource(R.string.integration_secret_copy))
        }
    }
}
