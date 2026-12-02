package org.getmikan.satsuma.core.data.profiles

import java.io.IOException
import java.time.Duration
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.http.await
import org.getmikan.satsuma.core.data.error.UserFacingException
import org.getmikan.satsuma.core.model.ContractPatterns

/**
 * Downloads subscriptions as a Citrus client: panels serve Citrus core features (PQ REALITY, desync)
 * to a `citrus/` user agent. At most 8 MiB, the profile limit of the daemon.
 */
class SubscriptionDownloader(
    private val httpClient: OkHttpClient,
    private val dispatchers: AppDispatchers,
) {
    /** @throws UserFacingException with the reason in user terms */
    suspend fun download(url: HttpUrl, coreVersion: String): DownloadedSubscription = withContext(dispatchers.io) {
        val request = Request.Builder().url(url).header(USER_AGENT, userAgent(coreVersion)).build()
        try {
            httpClient.newCall(request).await().use(::read)
        } catch (e: IOException) {
            throw UserFacingException(AppError.DownloadFailed, e)
        }
    }

    private fun read(response: Response): DownloadedSubscription {
        if (!response.isSuccessful) throw UserFacingException(AppError.DownloadHttp(response.code))
        val body = response.body
        if (body.contentLength() > MAX_BYTES) throw UserFacingException(AppError.ProfileTooLarge)
        val source = body.source()
        if (source.request(MAX_BYTES + 1L)) throw UserFacingException(AppError.ProfileTooLarge)
        val content = source.buffer.readUtf8().removePrefix(BYTE_ORDER_MARK)
        if (content.isBlank()) throw UserFacingException(AppError.DownloadEmpty)
        return DownloadedSubscription(
            content = content,
            quota = SubscriptionHeaders.quota(response.header(SubscriptionHeaders.USER_INFO)),
            updateIntervalHours = SubscriptionHeaders.updateIntervalHours(response.header(SubscriptionHeaders.UPDATE_INTERVAL)),
            fileName = SubscriptionHeaders.fileName(response.header(SubscriptionHeaders.CONTENT_DISPOSITION)),
        )
    }

    companion object {
        private const val USER_AGENT = "User-Agent"
        private const val MAX_BYTES = ContractPatterns.MAX_PROFILE_BYTES.toLong()
        private const val BYTE_ORDER_MARK = "\uFEFF"
        private val CONNECT_TIMEOUT: Duration = Duration.ofSeconds(15)
        private val READ_TIMEOUT: Duration = Duration.ofSeconds(30)
        private val CALL_TIMEOUT: Duration = Duration.ofSeconds(60)

        /**
         * The mihomo release the bundled Citrus is synced with (Citrus v1.0.0-beta.3, see
         * scripts/versions.env); bump it with the core. Panels read the version after `clash.meta/`
         * as mihomo's and leave out what an older mihomo lacks: given Citrus' own 1.0.0 there,
         * they drop XHTTP (mihomo 1.19.22) and XHTTP uploading with GET (1.19.32).
         */
        const val MIHOMO_BASE = "v1.19.34"

        /**
         * `clash.meta/<mihomo base> citrus/<core>`: panels detect a mihomo client and its features by
         * the first token and Citrus by the second. The core version is unknown before the core first
         * ran; the mihomo base still goes out then.
         */
        fun userAgent(coreVersion: String): String =
            if (coreVersion.isBlank()) "clash.meta/$MIHOMO_BASE citrus" else "clash.meta/$MIHOMO_BASE citrus/$coreVersion"

        /** Never downgrades https to http on a redirect. */
        fun httpClient(): OkHttpClient = OkHttpClient.Builder()
            .followSslRedirects(false)
            .connectTimeout(CONNECT_TIMEOUT)
            .readTimeout(READ_TIMEOUT)
            .callTimeout(CALL_TIMEOUT)
            .build()
    }
}
