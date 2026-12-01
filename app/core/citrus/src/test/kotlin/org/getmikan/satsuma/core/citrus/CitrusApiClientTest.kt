package org.getmikan.satsuma.core.citrus

import app.cash.turbine.test
import java.net.InetAddress
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import mockwebserver3.RecordedRequest
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.getmikan.satsuma.core.citrus.model.CitrusLogLevel
import org.getmikan.satsuma.core.citrus.model.GroupKind
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.testing.redirectedTo

class CitrusApiClientTest {
    private val server = MockWebServer()
    private lateinit var daemon: FakeDaemonApi
    private lateinit var client: CitrusApiClient

    @BeforeTest
    fun setUp() {
        server.start(InetAddress.getByName("127.0.0.1"), 0)
        useSecrets(SECRET_A)
    }

    @AfterTest
    fun tearDown() {
        server.close()
    }

    /** satsumad hands out [secrets] in turn for [controller]; the sockets go to the test server. */
    private fun useSecrets(vararg secrets: String, controller: String = CONTROLLER) {
        daemon = FakeDaemonApi()
        daemon.nextCredentials += secrets.map { CitrusCredentials(controllerUrl = controller, secret = it, uiUrl = "$controller/ui/") }
        client = CitrusApiClient(
            daemon = daemon,
            httpClient = CitrusHttpClients.rest().redirectedTo(server.port),
            socketClient = CitrusHttpClients.sockets().redirectedTo(server.port),
            dispatchers = AppDispatchers(io = Dispatchers.IO, default = Dispatchers.Default),
            logger = SilentLogger,
            reconnect = BackoffPolicy(initial = 10.milliseconds, max = 20.milliseconds),
        )
    }

    private fun json(body: String, code: Int = 200) = MockResponse(code = code, body = body)

    private fun upgrade(onOpen: (WebSocket) -> Unit) = MockResponse.Builder()
        .webSocketUpgrade(
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) = onOpen(webSocket)
            },
        )
        .build()

    private fun RecordedRequest.assertNoSecretInUrl() {
        assertFalse(url.toString().contains(SECRET_A) || url.toString().contains(SECRET_B), "secret leaked into $url")
    }

    @Test
    fun proxiesAreReadWithTheBearerSecretIncludingChains() = runTest {
        server.enqueue(json(PROXIES_JSON))

        val proxies = client.proxies()

        val chain = proxies.getValue("NL via DE")
        assertEquals(GroupKind.CHAIN, chain.groupKind)
        assertEquals(listOf(true, false), chain.hops.map { it.alive })
        assertEquals("de-1", chain.failedHop)
        assertEquals(GroupKind.SELECTOR, proxies.getValue("Proxy").groupKind)
        assertEquals(87, proxies.getValue("nl-1").lastDelay)
        assertNull(proxies.getValue("de-1").lastDelay, "a failed test has no delay")
        val request = server.takeRequest()
        assertEquals("Bearer $SECRET_A", request.headers["Authorization"])
        request.assertNoSecretInUrl()
    }

    @Test
    fun selectingANodeEscapesTheGroupName() = runTest {
        server.enqueue(MockResponse(code = 204))

        client.selectProxy("NL / Fast ⚡", "nl-1")

        val request = server.takeRequest()
        assertEquals("PUT", request.method)
        assertEquals(listOf("proxies", "NL / Fast ⚡"), request.url.pathSegments)
        assertEquals("""{"name":"nl-1"}""", request.body!!.utf8())
    }

    @Test
    fun failedDelayTestsAreNullOrEmpty() = runTest {
        server.enqueue(json("""{"delay":123}"""))
        server.enqueue(json("""{"message":"Timeout"}""", code = 504))
        server.enqueue(json("""{"message":"An error occurred in the delay test"}""", code = 503))
        server.enqueue(json("""{"message":"get delay: all proxies timeout"}""", code = 504))

        assertEquals(123, client.proxyDelay("nl-1", CitrusApiClient.DEFAULT_TEST_URL))
        assertNull(client.proxyDelay("nl-1", CitrusApiClient.DEFAULT_TEST_URL))
        assertNull(client.proxyDelay("nl-1", CitrusApiClient.DEFAULT_TEST_URL))
        assertEquals(emptyMap(), client.groupDelay("Proxy", CitrusApiClient.DEFAULT_TEST_URL))
        val first = server.takeRequest()
        assertEquals("5000", first.url.queryParameter("timeout"))
        assertEquals(CitrusApiClient.DEFAULT_TEST_URL, first.url.queryParameter("url"))
    }

    @Test
    fun aRefusedSecretIsFetchedAgainOnce() = runTest {
        useSecrets(SECRET_A, SECRET_B)
        server.enqueue(json("""{"message":"Unauthorized"}""", code = 401))
        server.enqueue(json("""{"mode":"global"}"""))

        client.config()

        assertEquals(2, daemon.calls.count { it == "citrusCredentials" })
        assertEquals("Bearer $SECRET_A", server.takeRequest().headers["Authorization"])
        assertEquals("Bearer $SECRET_B", server.takeRequest().headers["Authorization"])
    }

    @Test
    fun aSecondRefusalIsAnHttpError() = runTest {
        server.enqueue(json("""{"message":"Unauthorized"}""", code = 401))
        server.enqueue(json("""{"message":"Unauthorized"}""", code = 401))

        val error = assertFailsWith<CitrusApiException.Http> { client.rules() }

        assertEquals(401, error.status)
        assertEquals("Unauthorized", error.serverMessage)
    }

    @Test
    fun aControllerOffLoopbackIsRefused() = runTest {
        useSecrets(SECRET_A, controller = "http://192.168.1.10:$CONTROLLER_PORT")

        assertFailsWith<CitrusApiException.InvalidController> { client.proxies() }
        assertEquals(0, server.requestCount)
    }

    // SAT-003: any app can take a port from 1024 up while Citrus restarts.
    @Test
    fun aControllerOnAPortAnyAppCanBindIsRefused() = runTest {
        listOf("http://127.0.0.1:${SatsumaContract.PRIVILEGED_PORT_LIMIT}", "https://127.0.0.1:$CONTROLLER_PORT").forEach { controller ->
            useSecrets(SECRET_A, controller = controller)

            assertFailsWith<CitrusApiException.InvalidController>(controller) { client.version() }
        }
        assertEquals(0, server.requestCount)
        assertTrue(TrustedController.accepts(CONTROLLER))
        assertFalse(TrustedController.accepts("http://127.0.0.1:${SatsumaContract.PRIVILEGED_PORT_LIMIT}"))
    }

    // SAT-003: a restarted core has a new secret, and its old port may belong to another app for a moment.
    @Test
    fun aFailedCallAsksSatsumadForTheControllerAgain() = runTest {
        useSecrets(SECRET_A, SECRET_B)
        server.enqueue(json("""{"message":"not here"}""", code = 404))
        server.enqueue(json("""{"version":"v1.19.0"}"""))

        assertFailsWith<CitrusApiException.Http> { client.version() }
        client.version()

        assertEquals(2, daemon.calls.count { it == "citrusCredentials" })
        assertEquals("Bearer $SECRET_A", server.takeRequest().headers["Authorization"])
        assertEquals("Bearer $SECRET_B", server.takeRequest().headers["Authorization"])
    }

    @Test
    fun aCallThatWorkedKeepsTheCredentials() = runTest {
        server.enqueue(json("""{"version":"v1.19.0"}"""))
        server.enqueue(json("""{"version":"v1.19.0"}"""))

        client.version()
        client.version()

        assertEquals(1, daemon.calls.count { it == "citrusCredentials" })
    }

    @Test
    fun aFailedStreamAsksSatsumadForTheControllerAgain() = runTest {
        useSecrets(SECRET_A, SECRET_B)
        server.enqueue(json("""{"ticket":"ticket-one","expires_in":30}""", code = 201))
        server.enqueue(upgrade { socket -> socket.close(1001, "core restarting") })
        server.enqueue(json("""{"ticket":"ticket-two","expires_in":30}""", code = 201))
        server.enqueue(upgrade { socket -> socket.send("""{"up":5,"down":6,"upTotal":7,"downTotal":8}""") })

        client.traffic().test(timeout = FLOW_TIMEOUT) {
            assertEquals(5L, awaitItem().up)
            cancelAndIgnoreRemainingEvents()
        }

        assertEquals(2, daemon.calls.count { it == "citrusCredentials" })
        assertEquals("Bearer $SECRET_A", server.takeRequest().headers["Authorization"])
        server.takeRequest()
        assertEquals("Bearer $SECRET_B", server.takeRequest().headers["Authorization"], "the new ticket is asked for with the new secret")
    }

    @Test
    fun everySocketGetsItsOwnTicketAndNeverTheSecret() = runTest {
        server.enqueue(json("""{"ticket":"ticket-one","expires_in":30}""", code = 201))
        server.enqueue(upgrade { socket -> socket.send("""{"up":1,"down":2,"upTotal":3,"downTotal":4}"""); socket.close(1000, "bye") })
        server.enqueue(json("""{"ticket":"ticket-two","expires_in":30}""", code = 201))
        server.enqueue(upgrade { socket -> socket.send("""{"up":5,"down":6,"upTotal":7,"downTotal":8}""") })

        client.traffic().test(timeout = FLOW_TIMEOUT) {
            assertEquals(1L, awaitItem().up)
            assertEquals(5L, awaitItem().up)
            cancelAndIgnoreRemainingEvents()
        }

        val firstTicket = server.takeRequest()
        assertEquals("POST", firstTicket.method)
        assertEquals("/auth/ws-ticket", firstTicket.url.encodedPath)
        assertEquals("""{"path":"/traffic"}""", firstTicket.body!!.utf8())
        assertEquals("Bearer $SECRET_A", firstTicket.headers["Authorization"])
        val firstSocket = server.takeRequest()
        assertEquals("ticket-one", firstSocket.url.queryParameter("ticket"))
        assertNull(firstSocket.headers["Authorization"], "the socket authenticates with the ticket only")
        firstSocket.assertNoSecretInUrl()
        server.takeRequest()
        val secondSocket = server.takeRequest()
        assertEquals("ticket-two", secondSocket.url.queryParameter("ticket"), "a ticket is never reused")
        secondSocket.assertNoSecretInUrl()
    }

    @Test
    fun theTicketNamesTheQueryOfTheSocket() = runTest {
        server.enqueue(json("""{"ticket":"ticket-logs","expires_in":30}""", code = 201))
        server.enqueue(upgrade { socket -> socket.send("""{"type":"info","payload":"started"}""") })

        client.logs(CitrusLogLevel.INFO).test(timeout = FLOW_TIMEOUT) {
            assertEquals("started", awaitItem().payload)
            cancelAndIgnoreRemainingEvents()
        }

        assertEquals("""{"path":"/logs?level=info"}""", server.takeRequest().body!!.utf8())
        val socket = server.takeRequest()
        assertEquals("/logs", socket.url.encodedPath)
        assertEquals("info", socket.url.queryParameter("level"))
        assertTrue(socket.url.encodedQuery!!.startsWith("level=info&ticket="))
    }

    private companion object {
        const val SECRET_A = "secret-a-not-real"
        const val SECRET_B = "secret-b-not-real"
        const val CONTROLLER = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}"
        val CONTROLLER_PORT = SatsumaContract.CITRUS_CONTROLLER_ADDR.substringAfterLast(':')

        val PROXIES_JSON = """
            {"proxies":{
              "Proxy":{"name":"Proxy","type":"Selector","now":"nl-1","all":["nl-1","de-1","NL via DE"],"history":[],"udp":true},
              "NL via DE":{"name":"NL via DE","type":"Chain","now":"nl-1","all":["de-1","nl-1"],
                "hops":[{"name":"de-1","position":1,"alive":true},{"name":"nl-1","position":2,"alive":false}],
                "chainAlive":false,"failedHop":"de-1","failedHopPosition":2,"chainError":"timeout"},
              "nl-1":{"name":"nl-1","type":"Vless","history":[{"time":"2026-12-01T10:00:00.123456789+03:00","delay":87}],"alive":true},
              "de-1":{"name":"de-1","type":"Trojan","history":[{"time":"2026-12-01T10:00:00Z","delay":0}],"alive":false,"extra":{}}
            }}
        """.trimIndent()
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
