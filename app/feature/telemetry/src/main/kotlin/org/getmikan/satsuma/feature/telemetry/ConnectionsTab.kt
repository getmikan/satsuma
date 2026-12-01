package org.getmikan.satsuma.feature.telemetry

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.SyncAlt
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.citrus.model.CitrusConnection
import org.getmikan.satsuma.core.ui.component.EmptyState
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.format.formatBytes

@Composable
internal fun ConnectionsTab(state: TelemetryUiState, onClose: (String) -> Unit) {
    if (!state.coreRunning) return CoreStopped()
    val snapshot = state.connections ?: return SkeletonList()
    val active = snapshot.active
    Column {
        Text(
            pluralStringResource(R.plurals.telemetry_summary, active.size, active.size, formatBytes(snapshot.uploadTotal), formatBytes(snapshot.downloadTotal)),
            style = MaterialTheme.typography.bodyMedium,
            modifier = Modifier.padding(16.dp),
        )
        if (active.isEmpty()) {
            EmptyState(Icons.Outlined.SyncAlt, stringResource(R.string.telemetry_no_connections), stringResource(R.string.telemetry_no_connections_body))
            return@Column
        }
        LazyColumn {
            items(active, key = { it.id }) { connection -> ConnectionRow(connection, onClose) }
        }
    }
}

@Composable
private fun ConnectionRow(connection: CitrusConnection, onClose: (String) -> Unit) {
    val metadata = connection.metadata
    ListItem(
        overlineContent = { Text(stringResource(R.string.telemetry_connection_overline, metadata.network.uppercase(), connection.rule)) },
        supportingContent = {
            Text(
                stringResource(
                    R.string.telemetry_connection_line,
                    connection.chains.reversed().joinToString(stringResource(R.string.telemetry_chain_separator)),
                    formatBytes(connection.upload),
                    formatBytes(connection.download),
                ),
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        },
        trailingContent = {
            IconButton(onClick = { onClose(connection.id) }) {
                Icon(Icons.Outlined.Close, stringResource(R.string.telemetry_close_one, metadata.target))
            }
        },
    ) {
        Text(stringResource(R.string.telemetry_connection_target, metadata.target, metadata.destinationPort), maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}
