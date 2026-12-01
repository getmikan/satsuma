package org.getmikan.satsuma.core.ui.component

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector

/** Nothing to list yet, with what to do about it. */
@Composable
fun EmptyState(
    icon: ImageVector,
    title: String,
    body: String,
    modifier: Modifier = Modifier,
    actionLabel: String? = null,
    onAction: (() -> Unit)? = null,
) {
    MessageState(icon = icon, title = title, body = body, modifier = modifier, actionLabel = actionLabel, onAction = onAction)
}
