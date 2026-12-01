package org.getmikan.satsuma.feature.dashboard

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.GuardStatus
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone
import org.getmikan.satsuma.core.ui.format.formatBytes

/** Anti-Leak Lock: on or off, in the kernel or not, how many apps and what it blocked. */
@Composable
internal fun LockCard(guard: GuardStatus) {
    Card(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(R.string.dashboard_lock), style = MaterialTheme.typography.titleMedium)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                StatusChip(lockStateText(guard), lockTone(guard))
                if (guard.trustedHomeActive) StatusChip(stringResource(R.string.dashboard_lock_trusted_home), StatusTone.WARNING)
            }
            val locked = guard.locked.size
            Text(pluralStringResource(R.plurals.dashboard_locked_apps, locked, locked), style = MaterialTheme.typography.bodyMedium)
            val unresolved = guard.locked.count { !it.resolved }
            if (unresolved > 0) {
                Text(
                    pluralStringResource(R.plurals.dashboard_locked_missing, unresolved, unresolved),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Text(
                pluralStringResource(R.plurals.dashboard_blocked, guard.blockedPackets.toPluralCount(), guard.blockedPackets, formatBytes(guard.blockedBytes)),
                style = MaterialTheme.typography.bodyMedium,
            )
        }
    }
}

@Composable
private fun lockStateText(guard: GuardStatus): String = stringResource(
    when {
        !guard.enabled -> R.string.dashboard_lock_off
        guard.active -> R.string.dashboard_lock_active
        else -> R.string.dashboard_lock_inactive
    },
)

private fun lockTone(guard: GuardStatus): StatusTone = when {
    !guard.enabled -> StatusTone.NEUTRAL
    guard.active -> StatusTone.POSITIVE
    else -> StatusTone.NEGATIVE
}

// Plural rules need an Int; counts above it only need the "many" form.
private fun Long.toPluralCount(): Int = coerceAtMost(Int.MAX_VALUE.toLong()).toInt()
