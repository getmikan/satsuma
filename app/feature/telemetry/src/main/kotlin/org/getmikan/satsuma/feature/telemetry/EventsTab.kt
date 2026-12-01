package org.getmikan.satsuma.feature.telemetry

import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.NotificationsNone
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.EmptyState

/** Core events as they arrive: chain health, provider updates, config reloads and the rest. */
@Composable
internal fun EventsTab(state: TelemetryUiState) {
    if (!state.coreRunning) return CoreStopped()
    if (state.events.isEmpty()) {
        EmptyState(Icons.Outlined.NotificationsNone, stringResource(R.string.telemetry_no_events), stringResource(R.string.telemetry_no_events_body))
        return
    }
    LazyColumn {
        items(state.events) { event ->
            ListItem(
                overlineContent = { Text(event.time) },
                supportingContent = {
                    event.data?.let {
                        Text(it.toString(), style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle), maxLines = 3, overflow = TextOverflow.Ellipsis)
                    }
                },
            ) {
                Text(event.type)
            }
        }
    }
}
