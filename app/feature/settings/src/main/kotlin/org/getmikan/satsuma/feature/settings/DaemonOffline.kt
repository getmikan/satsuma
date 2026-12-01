package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Card
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.api.DaemonConnectionState

/** Daemon settings need satsumad; the app settings above stay usable without it. */
@Composable
internal fun DaemonOffline(connection: DaemonConnectionState, onConnect: () -> Unit) {
    Card(Modifier.fillMaxWidth().padding(16.dp)) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(R.string.settings_daemon_offline), style = MaterialTheme.typography.titleMedium)
            Text(stringResource(R.string.settings_daemon_offline_body), style = MaterialTheme.typography.bodyMedium)
            val busy = connection is DaemonConnectionState.Connecting
            FilledTonalButton(onClick = onConnect, enabled = !busy) { Text(stringResource(R.string.settings_connect)) }
        }
    }
}
