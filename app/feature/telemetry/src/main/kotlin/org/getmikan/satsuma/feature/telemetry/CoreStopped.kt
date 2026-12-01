package org.getmikan.satsuma.feature.telemetry

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.PowerOff
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.ui.component.EmptyState

@Composable
internal fun CoreStopped() {
    EmptyState(
        icon = Icons.Outlined.PowerOff,
        title = stringResource(R.string.telemetry_core_stopped_title),
        body = stringResource(R.string.telemetry_core_stopped_body),
    )
}
