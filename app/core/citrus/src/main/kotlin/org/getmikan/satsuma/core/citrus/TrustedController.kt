package org.getmikan.satsuma.core.citrus

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import org.getmikan.satsuma.core.model.SatsumaContract

/**
 * Where the controller secret may go: plain http on loopback, on a port below
 * [SatsumaContract.PRIVILEGED_PORT_LIMIT]. Only root can listen there, so no app can take the port
 * while Citrus restarts and collect the secret.
 */
object TrustedController {
    private const val HTTP = "http"
    private val LOOPBACK_HOSTS = setOf("127.0.0.1", "localhost", "::1")

    fun accepts(url: String): Boolean = url.toHttpUrlOrNull()?.let(::accepts) ?: false

    internal fun accepts(url: HttpUrl): Boolean =
        url.scheme == HTTP && url.host in LOOPBACK_HOSTS && url.port < SatsumaContract.PRIVILEGED_PORT_LIMIT
}
