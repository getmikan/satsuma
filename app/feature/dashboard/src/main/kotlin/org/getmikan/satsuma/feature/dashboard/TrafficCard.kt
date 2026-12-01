package org.getmikan.satsuma.feature.dashboard

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.citrus.model.CitrusMemory
import org.getmikan.satsuma.core.citrus.model.CitrusTraffic
import org.getmikan.satsuma.core.ui.chart.Sparkline
import org.getmikan.satsuma.core.ui.chart.TrafficChart
import org.getmikan.satsuma.core.ui.format.formatBytes
import org.getmikan.satsuma.core.ui.format.formatSpeed

/** Speed and memory of the core over the last minute. */
@Composable
internal fun TrafficCard(coreRunning: Boolean, traffic: List<CitrusTraffic>, memory: List<CitrusMemory>) {
    Card(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(stringResource(R.string.dashboard_traffic), style = MaterialTheme.typography.titleMedium)
            if (!coreRunning) {
                Text(stringResource(R.string.dashboard_core_stopped), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                return@Column
            }
            val latest = traffic.lastOrNull() ?: CitrusTraffic()
            SpeedRow(latest)
            TrafficChart(
                upload = traffic.map { it.up },
                download = traffic.map { it.down },
                description = stringResource(R.string.dashboard_traffic_chart, formatSpeed(latest.up), formatSpeed(latest.down)),
                modifier = Modifier.fillMaxWidth().height(120.dp),
            )
            Text(
                stringResource(R.string.dashboard_totals, formatBytes(latest.upTotal), formatBytes(latest.downTotal)),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            MemoryRow(memory)
        }
    }
}

@Composable
private fun SpeedRow(latest: CitrusTraffic) {
    Row(horizontalArrangement = Arrangement.spacedBy(24.dp)) {
        SpeedValue(stringResource(R.string.dashboard_upload), formatSpeed(latest.up), MaterialTheme.colorScheme.tertiary)
        SpeedValue(stringResource(R.string.dashboard_download), formatSpeed(latest.down), MaterialTheme.colorScheme.primary)
    }
}

@Composable
private fun SpeedValue(label: String, value: String, color: Color) {
    Column {
        Text(label, style = MaterialTheme.typography.labelMedium, color = color)
        Text(value, style = MaterialTheme.typography.headlineSmall)
    }
}

@Composable
private fun MemoryRow(memory: List<CitrusMemory>) {
    val latest = memory.lastOrNull() ?: return
    val text = if (latest.limit > 0) {
        stringResource(R.string.dashboard_memory_limited, formatBytes(latest.inUse), formatBytes(latest.limit))
    } else {
        stringResource(R.string.dashboard_memory, formatBytes(latest.inUse))
    }
    Text(text, style = MaterialTheme.typography.bodyMedium)
    Sparkline(memory.map { it.inUse }, description = text, modifier = Modifier.fillMaxWidth().height(40.dp))
}
