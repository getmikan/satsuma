package org.getmikan.satsuma.feature.proxies

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.citrus.model.ChainHealth
import org.getmikan.satsuma.core.data.proxies.ProxyGroup
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone

/** The hops of a chain in order with their health; a newer chain.health event wins over the loaded state. */
@Composable
internal fun ChainHops(group: ProxyGroup, health: ChainHealth?) {
    val chain = group.chain ?: return
    val alive = health?.alive ?: chain.alive
    val failedPosition = if (health != null) health.position.takeIf { !health.alive } else chain.failedPosition
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            chain.hops.forEach { hop ->
                val tone = when {
                    failedPosition == hop.position -> StatusTone.NEGATIVE
                    hop.alive == true || (alive == true && failedPosition == null) -> StatusTone.POSITIVE
                    else -> StatusTone.NEUTRAL
                }
                StatusChip(stringResource(R.string.proxies_hop, hop.position, hop.name), tone)
            }
        }
        val error = health?.error?.takeIf { it.isNotBlank() } ?: chain.error
        val summary = when (alive) {
            true -> stringResource(R.string.proxies_chain_alive)
            false -> stringResource(R.string.proxies_chain_down, error.orEmpty())
            null -> stringResource(R.string.proxies_chain_unchecked)
        }
        Text(summary, style = MaterialTheme.typography.bodySmall, color = if (alive == false) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant)
    }
}
