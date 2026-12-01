package org.getmikan.satsuma.feature.telemetry

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Notes
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.EmptyState

@Composable
internal fun LogsTab(state: TelemetryUiState, viewModel: TelemetryViewModel) {
    val filter = state.logFilter
    Column {
        Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            LogSource.entries.forEach { source ->
                FilterChip(selected = filter.source == source, onClick = { viewModel.setLogSource(source) }, label = { Text(stringResource(source.labelRes())) })
            }
            LogFilter.LEVELS.forEach { level ->
                FilterChip(selected = filter.minimum == level, onClick = { viewModel.setLogLevel(level) }, label = { Text(stringResource(level.labelRes())) })
            }
        }
        if (state.logs.isEmpty()) {
            EmptyState(Icons.AutoMirrored.Outlined.Notes, stringResource(R.string.telemetry_no_logs), stringResource(R.string.telemetry_no_logs_body))
            return@Column
        }
        val list = rememberLazyListState()
        LaunchedEffect(state.logs.size) { list.scrollToItem(state.logs.lastIndex) }
        SelectionContainer {
            LazyColumn(state = list, modifier = Modifier.padding(horizontal = 16.dp)) {
                items(state.logs) { entry -> LogLineText(entry) }
            }
        }
    }
}

@Composable
private fun LogLineText(entry: LogEntry) {
    val color = when (entry.level) {
        LogLevel.ERROR -> MaterialTheme.colorScheme.error
        LogLevel.WARNING -> MaterialTheme.colorScheme.tertiary
        LogLevel.DEBUG -> MaterialTheme.colorScheme.outline
        LogLevel.INFO, LogLevel.SILENT -> MaterialTheme.colorScheme.onSurface
    }
    Text(entry.message, style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle), color = color, modifier = Modifier.padding(vertical = 2.dp))
}

private fun LogSource.labelRes(): Int = when (this) {
    LogSource.DAEMON -> R.string.telemetry_source_daemon
    LogSource.CITRUS -> R.string.telemetry_source_citrus
}

private fun LogLevel.labelRes(): Int = when (this) {
    LogLevel.DEBUG -> R.string.telemetry_level_debug
    LogLevel.INFO -> R.string.telemetry_level_info
    LogLevel.WARNING -> R.string.telemetry_level_warning
    LogLevel.ERROR, LogLevel.SILENT -> R.string.telemetry_level_error
}
