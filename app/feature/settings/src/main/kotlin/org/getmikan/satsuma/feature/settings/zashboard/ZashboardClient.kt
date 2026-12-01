package org.getmikan.satsuma.feature.settings.zashboard

import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient

/** Keeps the WebView on the dashboard's own loopback origin and hands it the backend once a page is up. */
internal class ZashboardClient(private val target: ZashboardTarget) : WebViewClient() {

    override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean =
        !target.isOwnOrigin(request.url.toString())

    override fun onPageFinished(view: WebView, url: String) {
        // The script reloads the page once when it had to store the backend; later loads find it ready.
        if (target.isOwnOrigin(url)) view.evaluateJavascript(ZashboardScripts.connect(target), null)
    }
}
