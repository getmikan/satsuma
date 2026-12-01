package org.getmikan.satsuma.feature.apps

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.SplitMode

private val SPLIT_MODES = listOf(SplitMode.ALL, SplitMode.INCLUDE, SplitMode.EXCLUDE)

@Composable
internal fun SplitTab(state: AppsUiState, viewModel: AppsViewModel) {
    AppList(
        state = state,
        viewModel = viewModel,
        header = { SplitModePicker(state.splitMode, viewModel::setSplitMode) },
        trailing = { row ->
            SelectionBox(
                checked = row.split,
                enabled = state.splitMode != SplitMode.ALL,
                label = row.entry.label,
                onCheckedChange = { viewModel.setSplit(row.entry, it) },
            )
        },
    )
}

@Composable
private fun SplitModePicker(mode: SplitMode, onChange: (SplitMode) -> Unit) {
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            SPLIT_MODES.forEachIndexed { index, option ->
                SegmentedButton(
                    selected = mode == option,
                    onClick = { onChange(option) },
                    shape = SegmentedButtonDefaults.itemShape(index, SPLIT_MODES.size),
                ) { Text(stringResource(option.labelRes())) }
            }
        }
        Text(stringResource(mode.hintRes()), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

private fun SplitMode.labelRes(): Int = when (this) {
    SplitMode.ALL -> R.string.apps_split_all
    SplitMode.INCLUDE -> R.string.apps_split_include
    SplitMode.EXCLUDE -> R.string.apps_split_exclude
}

private fun SplitMode.hintRes(): Int = when (this) {
    SplitMode.ALL -> R.string.apps_split_all_hint
    SplitMode.INCLUDE -> R.string.apps_split_include_hint
    SplitMode.EXCLUDE -> R.string.apps_split_exclude_hint
}
