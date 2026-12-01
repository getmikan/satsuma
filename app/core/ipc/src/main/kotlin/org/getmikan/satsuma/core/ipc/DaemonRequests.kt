package org.getmikan.satsuma.core.ipc

import okhttp3.HttpUrl
import okhttp3.Request
import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.SatsumaContract

/** Requests to the app channel of satsumad: loopback only, the token only in the Authorization header. */
internal object DaemonRequests {
    private const val HTTP = "http"
    private const val AUTHORIZATION = "Authorization"
    private const val BEARER = "Bearer "

    fun url(grant: AuthGrant, path: String): HttpUrl.Builder = HttpUrl.Builder()
        .scheme(HTTP)
        .host(SatsumaContract.LOOPBACK_HOST)
        .port(grant.port)
        .encodedPath(path)

    fun authorized(url: HttpUrl, grant: AuthGrant): Request.Builder =
        Request.Builder().url(url).header(AUTHORIZATION, BEARER + grant.token)
}
