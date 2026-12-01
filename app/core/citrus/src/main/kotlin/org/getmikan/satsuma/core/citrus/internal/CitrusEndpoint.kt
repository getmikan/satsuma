package org.getmikan.satsuma.core.citrus.internal

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import org.getmikan.satsuma.core.citrus.CitrusApiException
import org.getmikan.satsuma.core.citrus.TrustedController
import org.getmikan.satsuma.core.model.CitrusCredentials

/** Where the controller is and its secret; the secret only ever goes into Authorization headers. */
internal class CitrusEndpoint private constructor(val baseUrl: HttpUrl, val secret: String) {

    override fun toString(): String = "CitrusEndpoint($baseUrl)"

    companion object {
        /** Refuses any address [TrustedController] does not accept: the secret must never reach another app. */
        fun from(credentials: CitrusCredentials): CitrusEndpoint {
            val url = credentials.controllerUrl.toHttpUrlOrNull()
            if (url == null || !TrustedController.accepts(url) || credentials.secret.isEmpty()) {
                throw CitrusApiException.InvalidController()
            }
            return CitrusEndpoint(url, credentials.secret)
        }
    }
}
