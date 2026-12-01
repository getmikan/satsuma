package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateProgress
import org.getmikan.satsuma.core.model.CoreUpdateState
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone

/** core.update for the core binary, the dashboard and geodata; progress arrives as daemon events. */
@Composable
internal fun UpdatesSection(state: SettingsUiState, viewModel: SettingsViewModel) {
    Column {
        SectionHeader(stringResource(R.string.settings_section_updates))
        ChoiceRow(
            title = stringResource(R.string.settings_update_channel),
            options = CoreUpdateChannel.entries,
            selected = state.updateChannel,
            label = { stringResource(it.labelRes()) },
            onSelect = viewModel::setUpdateChannel,
        )
        CoreUpdateTarget.entries.forEach { target -> UpdateRow(target, state.updates[target], viewModel) }
    }
}

@Composable
private fun UpdateRow(target: CoreUpdateTarget, progress: CoreUpdateProgress?, viewModel: SettingsViewModel) {
    Row(Modifier.padding(horizontal = 16.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Column(Modifier.weight(1f)) {
            Text(stringResource(target.labelRes()), style = MaterialTheme.typography.bodyLarge)
            progress?.message?.takeIf { it.isNotBlank() }?.let { Text(it, style = MaterialTheme.typography.bodySmall) }
        }
        progress?.let { StatusChip(stringResource(it.state.labelRes()), it.state.tone()) }
        FilledTonalButton(onClick = { viewModel.startUpdate(target) }, enabled = progress?.state != CoreUpdateState.STARTED) {
            Text(stringResource(R.string.settings_update_start))
        }
    }
}

private fun CoreUpdateTarget.labelRes(): Int = when (this) {
    CoreUpdateTarget.CORE -> R.string.settings_update_core
    CoreUpdateTarget.UI -> R.string.settings_update_ui
    CoreUpdateTarget.GEO -> R.string.settings_update_geo
}

private fun CoreUpdateChannel.labelRes(): Int = when (this) {
    CoreUpdateChannel.RELEASE -> R.string.settings_channel_release
    CoreUpdateChannel.MAIN -> R.string.settings_channel_main
    CoreUpdateChannel.DEV -> R.string.settings_channel_dev
}

private fun CoreUpdateState.labelRes(): Int = when (this) {
    CoreUpdateState.STARTED -> R.string.settings_update_running
    CoreUpdateState.DONE -> R.string.settings_update_done
    CoreUpdateState.FAILED -> R.string.settings_update_failed
}

private fun CoreUpdateState.tone(): StatusTone = when (this) {
    CoreUpdateState.STARTED -> StatusTone.WARNING
    CoreUpdateState.DONE -> StatusTone.POSITIVE
    CoreUpdateState.FAILED -> StatusTone.NEGATIVE
}
