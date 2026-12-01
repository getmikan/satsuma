package org.getmikan.satsuma.feature.proxies

import androidx.compose.foundation.layout.Column
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import org.getmikan.satsuma.core.data.proxies.ProxyMember
import org.getmikan.satsuma.core.ui.component.StatusTone
import org.getmikan.satsuma.core.ui.label.delayTone
import org.getmikan.satsuma.core.ui.R as UiR

/** A member with its last delay; the chosen one is selected. */
@Composable
internal fun NodeChip(member: ProxyMember, selected: Boolean, enabled: Boolean, onClick: () -> Unit) {
    FilterChip(
        selected = selected,
        onClick = onClick,
        enabled = enabled,
        label = {
            Column {
                Text(member.name, maxLines = 1, overflow = TextOverflow.Ellipsis)
                DelayText(member.delay, tested = !member.isGroup)
            }
        },
    )
}

@Composable
internal fun DelayText(delay: Int?, tested: Boolean) {
    if (!tested) return
    val colors = MaterialTheme.colorScheme
    val color = when (delayTone(delay)) {
        StatusTone.POSITIVE -> colors.primary
        StatusTone.NEUTRAL -> colors.onSurfaceVariant
        StatusTone.WARNING -> colors.tertiary
        StatusTone.NEGATIVE -> colors.error
    }
    val text = if (delay == null) stringResource(UiR.string.delay_failed) else stringResource(UiR.string.format_delay, delay)
    Text(text, style = MaterialTheme.typography.labelSmall, color = color)
}
