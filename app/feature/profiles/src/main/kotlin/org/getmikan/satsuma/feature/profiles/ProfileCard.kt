package org.getmikan.satsuma.feature.profiles

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Cloud
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearWavyProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import java.time.Instant
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.data.profiles.SubscriptionDetails
import org.getmikan.satsuma.core.data.profiles.TrafficQuota
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone
import org.getmikan.satsuma.core.ui.error.message
import org.getmikan.satsuma.core.ui.format.Formats
import org.getmikan.satsuma.core.ui.format.formatBytes

@Composable
internal fun ProfileCard(
    profile: ProfileItem,
    busy: Boolean,
    onActivate: () -> Unit,
    onUpdate: () -> Unit,
    onEdit: () -> Unit,
    onSettings: () -> Unit,
) {
    ElevatedCard(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Header(profile)
            Text(sourceLine(profile), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            profile.subscription?.let { SubscriptionState(it) }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                if (!profile.active) FilledTonalButton(onClick = onActivate, enabled = !busy) { Text(stringResource(R.string.profiles_activate)) }
                if (profile.subscription != null) OutlinedButton(onClick = onUpdate, enabled = !busy) { Text(stringResource(R.string.profiles_update)) }
                TextButton(onClick = onEdit, enabled = !busy) { Text(stringResource(R.string.profiles_edit)) }
                TextButton(onClick = onSettings, enabled = !busy) { Text(stringResource(R.string.profiles_settings)) }
            }
        }
    }
}

@Composable
private fun Header(profile: ProfileItem) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(if (profile.subscription != null) Icons.Outlined.Cloud else Icons.Outlined.Description, contentDescription = null)
        Text(profile.name, style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f))
        if (profile.active) StatusChip(stringResource(R.string.profiles_active), StatusTone.POSITIVE)
    }
}

@Composable
private fun sourceLine(profile: ProfileItem): String {
    val updated = Formats.relativeTime(profile.updatedAt, Instant.now())
    val subscription = profile.subscription ?: return stringResource(R.string.profiles_local_line, formatBytes(profile.sizeBytes), updated)
    return stringResource(R.string.profiles_subscription_line, subscription.host, updated)
}

@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
private fun SubscriptionState(subscription: SubscriptionDetails) {
    subscription.quota?.let { quota -> QuotaLine(quota) }
    Text(autoUpdateLine(subscription.autoUpdateHours), style = MaterialTheme.typography.bodySmall)
    subscription.lastError?.let { error ->
        Text(
            stringResource(R.string.profiles_last_error, error.message()),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.error,
        )
    }
}

@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
private fun QuotaLine(quota: TrafficQuota) {
    if (quota.total > 0) {
        LinearWavyProgressIndicator(progress = { (quota.used.toFloat() / quota.total).coerceIn(0f, 1f) }, modifier = Modifier.fillMaxWidth())
        Text(stringResource(R.string.profiles_quota, formatBytes(quota.used), formatBytes(quota.total)), style = MaterialTheme.typography.bodySmall)
    } else {
        Text(stringResource(R.string.profiles_quota_unlimited, formatBytes(quota.used)), style = MaterialTheme.typography.bodySmall)
    }
    quota.expireAt?.let { Text(stringResource(R.string.profiles_expires, Formats.date(it)), style = MaterialTheme.typography.bodySmall) }
}

@Composable
private fun autoUpdateLine(hours: Int): String {
    val choice = AutoUpdateChoice.of(hours)
    return when {
        hours == 0 -> stringResource(R.string.profiles_auto_update_off)
        choice != null -> stringResource(R.string.profiles_auto_update, stringResource(choice.label))
        else -> pluralStringResource(R.plurals.profiles_auto_update_hours, hours, hours)
    }
}
