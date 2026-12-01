package org.getmikan.satsuma.feature.dashboard

import androidx.annotation.StringRes
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.ui.component.StatusTone

@StringRes
internal fun DaemonState.labelRes(): Int = when (this) {
    DaemonState.STOPPED -> R.string.dashboard_state_stopped
    DaemonState.STARTING -> R.string.dashboard_state_starting
    DaemonState.RUNNING -> R.string.dashboard_state_running
    DaemonState.RESTARTING -> R.string.dashboard_state_restarting
    DaemonState.PAUSED -> R.string.dashboard_state_paused
    DaemonState.FAILSAFE -> R.string.dashboard_state_failsafe
    DaemonState.STOPPING -> R.string.dashboard_state_stopping
}

internal fun DaemonState.tone(): StatusTone = when (this) {
    DaemonState.RUNNING -> StatusTone.POSITIVE
    DaemonState.STOPPED -> StatusTone.NEUTRAL
    DaemonState.FAILSAFE -> StatusTone.NEGATIVE
    DaemonState.STARTING, DaemonState.RESTARTING, DaemonState.PAUSED, DaemonState.STOPPING -> StatusTone.WARNING
}
