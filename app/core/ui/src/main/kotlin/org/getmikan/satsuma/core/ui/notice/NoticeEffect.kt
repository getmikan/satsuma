package org.getmikan.satsuma.core.ui.notice

import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.platform.LocalResources
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.ui.error.message

/** Shows [notice] in [snackbar] once, then reports it as shown. */
@Composable
fun NoticeEffect(notice: Notice?, snackbar: SnackbarHostState, onShown: () -> Unit) {
    val resources = LocalResources.current
    val scope = rememberCoroutineScope()
    val shown by rememberUpdatedState(onShown)
    LaunchedEffect(notice) {
        val text = when (notice) {
            null -> return@LaunchedEffect
            is Notice.Failure -> notice.error.message(resources)
            is Notice.Done -> resources.getString(notice.message)
        }
        // Consumed first, so the same notice can come again. That changes the key and cancels this
        // effect, so the snackbar runs in the screen's scope instead and is not dismissed with it.
        shown()
        scope.launch { snackbar.showSnackbar(text) }
    }
}
