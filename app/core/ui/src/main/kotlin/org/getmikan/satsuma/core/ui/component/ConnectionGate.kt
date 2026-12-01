package org.getmikan.satsuma.core.ui.component

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Extension
import androidx.compose.material.icons.outlined.LinkOff
import androidx.compose.material.icons.outlined.PowerOff
import androidx.compose.material.icons.outlined.Security
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.LoadingIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.R

/**
 * Shows [content] only while satsumad is connected. A dropped connection is retried at once; the
 * other states explain what is missing (root, module, daemon) and offer a retry.
 */
@Composable
fun ConnectionGate(
    state: DaemonConnectionState,
    onConnect: () -> Unit,
    modifier: Modifier = Modifier,
    content: @Composable () -> Unit,
) {
    val connect by rememberUpdatedState(onConnect)
    LaunchedEffect(state) {
        if (state is DaemonConnectionState.Disconnected) connect()
    }
    when (state) {
        is DaemonConnectionState.Connected -> content()
        DaemonConnectionState.Disconnected, DaemonConnectionState.Connecting -> Connecting(modifier)
        else -> ConnectionProblem(state, onConnect, modifier)
    }
}

@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
private fun Connecting(modifier: Modifier) {
    Box(modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(16.dp)) {
            LoadingIndicator()
            Text(stringResource(R.string.connection_connecting), style = MaterialTheme.typography.bodyMedium)
        }
    }
}

/** The full-screen explanation of a connection state other than connected. */
@Composable
fun ConnectionProblem(state: DaemonConnectionState, onRetry: () -> Unit, modifier: Modifier = Modifier) {
    val problem = ConnectionProblemText.of(state)
    MessageState(
        icon = when (state) {
            DaemonConnectionState.NoRoot -> Icons.Outlined.Security
            DaemonConnectionState.ModuleMissing -> Icons.Outlined.Extension
            DaemonConnectionState.DaemonNotRunning -> Icons.Outlined.PowerOff
            else -> Icons.Outlined.LinkOff
        },
        title = stringResource(problem.title),
        body = stringResource(problem.body),
        detail = (state as? DaemonConnectionState.Failed)?.message,
        actionLabel = stringResource(R.string.action_retry),
        onAction = onRetry,
        modifier = modifier.padding(24.dp),
    )
}
