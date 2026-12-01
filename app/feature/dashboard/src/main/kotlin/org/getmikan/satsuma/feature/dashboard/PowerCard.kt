package org.getmikan.satsuma.feature.dashboard

import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.PowerSettingsNew
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.Icon
import androidx.compose.material3.LoadingIndicator
import androidx.compose.material3.MaterialShapes
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.toShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import java.time.Instant
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.format.Formats
import org.getmikan.satsuma.core.ui.label.labelRes

private val REASON_STATES = setOf(DaemonState.FAILSAFE, DaemonState.PAUSED, DaemonState.RESTARTING)
private val POWER_ACTIONS = setOf(DashboardAction.START, DashboardAction.STOP, DashboardAction.RESTART)

/** The big switch with the state, the data plane and the active profile next to it. */
@Composable
internal fun PowerCard(status: DaemonStatus, proxyOn: Boolean, pending: DashboardAction?, onToggle: () -> Unit) {
    ElevatedCard(Modifier.fillMaxWidth()) {
        Row(Modifier.padding(20.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(20.dp)) {
            PowerButton(proxyOn, busy = pending in POWER_ACTIONS, enabled = pending == null, onClick = onToggle)
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                StatusChip(stringResource(status.state.labelRes()), status.state.tone())
                Text(modeLine(status), style = MaterialTheme.typography.titleMedium)
                Text(
                    stringResource(R.string.dashboard_since, Formats.relativeTime(status.stateSince, Instant.now())),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                ProfileLine(status)
            }
        }
        if (status.state in REASON_STATES && status.reason.isNotBlank()) ReasonPanel(status.reason)
    }
}

@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
private fun PowerButton(proxyOn: Boolean, busy: Boolean, enabled: Boolean, onClick: () -> Unit) {
    val container by animateColorAsState(if (proxyOn) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.surfaceContainerHighest, label = "power")
    val label = stringResource(if (proxyOn) R.string.dashboard_stop else R.string.dashboard_start)
    Surface(
        onClick = onClick,
        enabled = enabled,
        shape = if (proxyOn) MaterialShapes.Cookie9Sided.toShape() else CircleShape,
        color = container,
        contentColor = if (proxyOn) MaterialTheme.colorScheme.onPrimary else MaterialTheme.colorScheme.onSurface,
        modifier = Modifier.size(POWER_BUTTON_SIZE).semantics {
            contentDescription = label
            role = Role.Button
        },
    ) {
        Box(contentAlignment = Alignment.Center) {
            if (busy) LoadingIndicator() else Icon(Icons.Outlined.PowerSettingsNew, contentDescription = null, modifier = Modifier.size(40.dp))
        }
    }
}

@Composable
private fun modeLine(status: DaemonStatus): String {
    val requested = stringResource(status.mode.labelRes())
    val effective = status.effectiveMode
    if (effective == null || effective == status.mode) return stringResource(R.string.dashboard_mode, requested)
    return stringResource(R.string.dashboard_mode_effective, requested, stringResource(effective.labelRes()))
}

@Composable
private fun ProfileLine(status: DaemonStatus) {
    val profile = status.activeProfile
    Text(
        if (profile == null) stringResource(R.string.dashboard_no_profile) else stringResource(R.string.dashboard_profile, profile.name),
        style = MaterialTheme.typography.bodyMedium,
        color = if (profile == null) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurface,
    )
}

@Composable
private fun ReasonPanel(reason: String) {
    Surface(
        color = MaterialTheme.colorScheme.tertiaryContainer,
        contentColor = MaterialTheme.colorScheme.onTertiaryContainer,
        shape = MaterialTheme.shapes.medium,
        modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, bottom = 16.dp),
    ) {
        Text(stringResource(R.string.dashboard_reason, reason), style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(12.dp))
    }
}

private val POWER_BUTTON_SIZE = 96.dp
