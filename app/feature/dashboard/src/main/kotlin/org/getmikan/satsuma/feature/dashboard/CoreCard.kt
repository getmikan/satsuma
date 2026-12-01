package org.getmikan.satsuma.feature.dashboard

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.NetBackend

/** Versions and the packet filter: what support needs to know first. */
@Composable
internal fun CoreCard(status: DaemonStatus) {
    Card(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(R.string.dashboard_core), style = MaterialTheme.typography.titleMedium)
            val citrus = status.citrus
            val version = citrus.version.ifEmpty { stringResource(R.string.dashboard_version_unknown) }
            InfoLine(stringResource(R.string.dashboard_core_version, version, citrus.core.ifEmpty { CITRUS }))
            InfoLine(stringResource(R.string.dashboard_daemon_version, status.daemon.version))
            InfoLine(stringResource(R.string.dashboard_backend, stringResource(status.engine.backend.labelRes()), status.engine.capabilities.kernelRelease))
            if (citrus.restarts > 0) InfoLine(stringResource(R.string.dashboard_restarts, citrus.restarts))
            if (citrus.lastExit.isNotBlank()) InfoLine(stringResource(R.string.dashboard_last_exit, citrus.lastExit))
        }
    }
}

@Composable
private fun InfoLine(text: String) {
    Text(text, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
}

private fun NetBackend.labelRes(): Int = when (this) {
    NetBackend.NFTABLES -> R.string.dashboard_backend_nftables
    NetBackend.IPTABLES -> R.string.dashboard_backend_iptables
    NetBackend.NONE -> R.string.dashboard_backend_none
}

private const val CITRUS = "citrus"
