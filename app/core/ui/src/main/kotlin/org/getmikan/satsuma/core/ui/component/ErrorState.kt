package org.getmikan.satsuma.core.ui.component

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.ui.R
import org.getmikan.satsuma.core.ui.error.message

/** A screen that failed to load: the reason in plain words and a retry. */
@Composable
fun ErrorState(error: AppError, onRetry: () -> Unit, modifier: Modifier = Modifier) {
    MessageState(
        icon = Icons.Outlined.ErrorOutline,
        title = stringResource(R.string.error_title),
        body = error.message(),
        detail = (error as? AppError.ConfigInvalid)?.output,
        actionLabel = stringResource(R.string.action_retry),
        onAction = onRetry,
        modifier = modifier,
    )
}
