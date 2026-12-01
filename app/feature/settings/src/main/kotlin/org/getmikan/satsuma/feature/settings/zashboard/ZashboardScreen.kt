package org.getmikan.satsuma.feature.settings.zashboard

import android.annotation.SuppressLint
import android.webkit.WebSettings
import android.webkit.WebView
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.viewinterop.AndroidView
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.ui.component.BackButton
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.feature.settings.R
import org.koin.compose.viewmodel.koinViewModel

/**
 * zashboard of Citrus inside the app. The page keeps the controller secret in localStorage, so the
 * WebView storage is cleared before the page loads (a killed process may have left a secret there)
 * and whenever the screen goes away. System back walks the page history; the arrow and the last
 * back also blank the stored password first.
 */
@Composable
fun ZashboardScreen(onBack: () -> Unit, viewModel: ZashboardViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    ZashboardContent(state, onBack, viewModel::load)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ZashboardContent(state: LoadState<ZashboardTarget>, onBack: () -> Unit, onRetry: () -> Unit) {
    var webView by remember { mutableStateOf<WebView?>(null) }
    val target = (state as? LoadState.Ready)?.value
    val leave = {
        val view = webView
        if (view != null && target != null) view.evaluateJavascript(ZashboardScripts.forget(target)) { onBack() } else onBack()
    }
    BackHandler {
        val view = webView
        if (view != null && view.canGoBack()) view.goBack() else leave()
    }
    Scaffold(
        topBar = {
            TopAppBar(title = { Text(stringResource(R.string.settings_zashboard)) }, navigationIcon = { BackButton(leave) })
        },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            when (state) {
                LoadState.Loading -> SkeletonList()
                is LoadState.Failed -> ErrorState(state.error, onRetry)
                is LoadState.Ready -> DashboardView(state.value, onViewChanged = { webView = it })
            }
        }
    }
}

// zashboard is a JavaScript app served by Citrus; the client keeps navigation on its loopback origin.
@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun DashboardView(target: ZashboardTarget, onViewChanged: (WebView?) -> Unit) {
    AndroidView(
        factory = { context ->
            WebViewStorage.clear()
            WebView(context).apply {
                settings.javaScriptEnabled = true
                settings.domStorageEnabled = true
                settings.allowFileAccess = false
                settings.allowContentAccess = false
                settings.setSupportMultipleWindows(false)
                settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
                webViewClient = ZashboardClient(target)
                loadUrl(target.uiUrl)
                onViewChanged(this)
            }
        },
        onRelease = { view ->
            onViewChanged(null)
            view.destroy()
            WebViewStorage.clear()
        },
        modifier = Modifier.fillMaxSize(),
    )
}
