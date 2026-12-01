package org.getmikan.satsuma.core.ui.component

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.view.WindowManager
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.ui.platform.LocalView

/**
 * Keeps the screen out of screenshots, screen recordings and the recents preview while [active],
 * for content with secrets: profiles with proxy passwords, subscription links, the Intent API
 * secret. A dialog shown meanwhile takes the flag too (dialogs inherit it by default).
 */
@Composable
fun SecureWindowWhile(active: Boolean) {
    val view = LocalView.current
    DisposableEffect(active, view) {
        val window = view.context.findActivity()?.window
        if (active) window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        onDispose {
            if (active) window?.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }
}

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}
