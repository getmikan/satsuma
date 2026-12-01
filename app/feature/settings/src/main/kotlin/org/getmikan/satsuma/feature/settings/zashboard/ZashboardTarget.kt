package org.getmikan.satsuma.feature.settings.zashboard

import java.net.URI
import java.net.URISyntaxException
import org.getmikan.satsuma.core.citrus.TrustedController
import org.getmikan.satsuma.core.model.CitrusCredentials

/**
 * Where zashboard is served and how it reaches the controller. The secret stays in memory: it is
 * handed to the page's own storage by script, never put into a URL or the WebView history.
 */
class ZashboardTarget private constructor(val uiUrl: String, val host: String, val port: Int, val secret: String) {

    /** The page origin, as WebStorage names what the page keeps (its backends, the secret among them). */
    val origin: String
        get() = "$HTTP://$host:$port"

    /** Only the dashboard's own origin may be shown: http on the controller's loopback address. */
    fun isOwnOrigin(url: String): Boolean {
        val uri = parse(url) ?: return false
        return uri.scheme == HTTP && uri.host == host && uri.port == port
    }

    override fun toString(): String = "ZashboardTarget($uiUrl)"

    companion object {
        private const val HTTP = "http"
        private val LOOPBACK = setOf("127.0.0.1", "localhost")

        /**
         * Null unless the UI and the controller share one origin that [TrustedController] accepts (plain
         * http on loopback, below the ports any app can bind) with an explicit port, and a secret is set.
         */
        fun from(credentials: CitrusCredentials): ZashboardTarget? {
            if (!TrustedController.accepts(credentials.uiUrl) || !TrustedController.accepts(credentials.controllerUrl)) return null
            val ui = parse(credentials.uiUrl) ?: return null
            val controller = parse(credentials.controllerUrl) ?: return null
            val sameOrigin = ui.host == controller.host && ui.port == controller.port
            if (!sameOrigin || ui.host !in LOOPBACK || ui.port <= 0 || credentials.secret.isEmpty()) return null
            return ZashboardTarget(credentials.uiUrl, ui.host, ui.port, credentials.secret)
        }

        private fun parse(url: String): URI? = try {
            URI(url)
        } catch (e: URISyntaxException) {
            null
        }
    }
}
