package org.getmikan.satsuma.feature.settings.zashboard

import android.webkit.WebStorage

/**
 * What pages stored in the app's WebView. zashboard keeps the controller secret in localStorage:
 * deleteAllData clears HTML5 Web Storage with the rest, while deleteOrigin leaves localStorage in
 * place. zashboard is the only page the app shows, so clearing everything loses nothing else.
 */
internal object WebViewStorage {
    fun clear() {
        WebStorage.getInstance().deleteAllData()
    }
}
