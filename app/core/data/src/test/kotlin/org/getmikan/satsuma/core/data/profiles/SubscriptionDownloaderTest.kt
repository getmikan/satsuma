package org.getmikan.satsuma.core.data.profiles

import java.net.InetAddress
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertTrue
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.Headers.Companion.headersOf
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.error.UserFacingException

class SubscriptionDownloaderTest {
    private val server = MockWebServer()
    private val downloader = SubscriptionDownloader(SubscriptionDownloader.httpClient(), AppDispatchers(Dispatchers.IO, Dispatchers.Default))

    @BeforeTest
    fun setUp() {
        server.start(InetAddress.getByName("127.0.0.1"), 0)
    }

    @AfterTest
    fun tearDown() {
        server.close()
    }

    @Test
    fun downloadsAsACitrusClientAndReadsThePanelHeaders() = runTest {
        server.enqueue(
            MockResponse(
                headers = headersOf(
                    "subscription-userinfo", "upload=1; download=2; total=10; expire=1700000000",
                    "profile-update-interval", "12",
                    "content-disposition", "attachment; filename=\"home.yaml\"",
                ),
                body = "\uFEFFproxies: []\n",
            ),
        )

        val downloaded = downloader.download(server.url("/sub/token"), "v1.0.0-beta.3")

        assertEquals("proxies: []\n", downloaded.content, "the byte order mark is dropped")
        assertEquals(10L, downloaded.quota?.total)
        assertEquals(12, downloaded.updateIntervalHours)
        assertEquals("home.yaml", downloaded.fileName)
        assertEquals("clash.meta/v1.19.34 citrus/v1.0.0-beta.3", server.takeRequest().headers["User-Agent"])
    }

    @Test
    fun anUnknownCoreVersionStillIdentifiesTheClient() {
        assertEquals("clash.meta/v1.19.34 citrus", SubscriptionDownloader.userAgent(""))
    }

    @Test
    fun theClashTokenCarriesAMihomoVersionPanelsCanCompare() {
        // Panels match `clash.meta/vX.Y.Z` and compare it with mihomo releases: XHTTP came in
        // 1.19.22 and its GET uplink in 1.19.32. Citrus' own 1.0.0 there hid such nodes.
        val (major, minor, patch) = Regex("""^clash\.meta/v(\d+)\.(\d+)\.(\d+) """)
            .find(SubscriptionDownloader.userAgent("v1.0.0-beta.3"))!!.destructured
        assertEquals(1, major.toInt())
        assertEquals(19, minor.toInt())
        assertTrue(patch.toInt() >= 32, "patch $patch")
    }

    @Test
    fun failuresCarryTheirReason() = runTest {
        server.enqueue(MockResponse(code = 403, body = "forbidden"))
        server.enqueue(MockResponse(body = "  \n"))
        server.enqueue(MockResponse(body = "x".repeat(8 * 1024 * 1024 + 1)))

        assertEquals(AppError.DownloadHttp(403), assertFailsWith<UserFacingException> { downloader.download(server.url("/a"), "") }.error)
        assertEquals(AppError.DownloadEmpty, assertFailsWith<UserFacingException> { downloader.download(server.url("/b"), "") }.error)
        assertEquals(AppError.ProfileTooLarge, assertFailsWith<UserFacingException> { downloader.download(server.url("/c"), "") }.error)
    }

    @Test
    fun anUnreachableServerIsADownloadFailure() = runTest {
        val url = server.url("/gone")
        server.close()

        assertEquals(AppError.DownloadFailed, assertFailsWith<UserFacingException> { downloader.download(url, "") }.error)
    }
}
