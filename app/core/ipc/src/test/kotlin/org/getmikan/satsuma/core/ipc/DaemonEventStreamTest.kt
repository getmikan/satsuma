package org.getmikan.satsuma.core.ipc

import app.cash.turbine.test
import java.net.InetAddress
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.ipc.fake.FakeRootShell
import org.getmikan.satsuma.core.ipc.fake.Grants
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.testing.redirectedTo

class DaemonEventStreamTest {
    private val server = MockWebServer()
    private lateinit var shell: FakeRootShell
    private lateinit var client: SatsumaDaemonClient
    private val warnings = mutableListOf<String>()

    private val recordingLogger = object : Logger {
        override fun info(tag: String, message: String) = Unit

        override fun warn(tag: String, message: String) {
            synchronized(warnings) { warnings += message }
        }
    }

    @BeforeTest
    fun setUp() {
        server.start(InetAddress.getByName("127.0.0.1"), 0)
        shell = FakeRootShell { Grants.granted(SatsumaContract.DEFAULT_APP_PORT) }
        // The grant names the contract port; the sockets go to the test server.
        client = SatsumaDaemonClient(
            rootShell = shell,
            rpcHttpClient = DaemonHttpClients.rpc().redirectedTo(server.port),
            eventsHttpClient = DaemonHttpClients.events().redirectedTo(server.port),
            clock = Grants.clock,
            logger = recordingLogger,
            dispatchers = AppDispatchers(io = Dispatchers.IO, default = Dispatchers.Default),
            reconnect = BackoffPolicy(initial = 10.milliseconds, max = 20.milliseconds),
        )
    }

    @AfterTest
    fun tearDown() {
        server.close()
    }

    private fun upgrade(onOpen: (WebSocket) -> Unit) = MockResponse.Builder()
        .webSocketUpgrade(
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) = onOpen(webSocket)
            },
        )
        .build()

    @Test
    fun eventsArriveOverAnAuthorizedSocketAndBadMessagesAreSkipped() = runTest {
        server.enqueue(
            upgrade { socket ->
                socket.send(Grants.fixture("event_status_changed.json"))
                socket.send("{not json")
                socket.send(Grants.fixture("event_log.json"))
            },
        )

        client.events(setOf("status.changed", "log")).test(timeout = FLOW_TIMEOUT) {
            assertIs<DaemonEvent.StatusChanged>(awaitItem())
            assertIs<DaemonEvent.Log>(awaitItem())
            cancelAndIgnoreRemainingEvents()
        }

        val upgradeRequest = server.takeRequest()
        assertEquals("/events", upgradeRequest.url.encodedPath)
        assertEquals("log,status.changed", upgradeRequest.url.queryParameter("types"))
        assertEquals("Bearer ${Grants.TOKEN_A}", upgradeRequest.headers["Authorization"])
        assertFalse(upgradeRequest.url.toString().contains(Grants.TOKEN_A), "the token never goes into the URL")
        assertEquals(1, synchronized(warnings) { warnings.count { it.startsWith("skipped a malformed daemon event") } })
    }

    @Test
    fun theStreamReconnectsAfterTheDaemonClosesIt() = runTest {
        server.enqueue(
            upgrade { socket ->
                socket.send(Grants.fixture("event_status_changed.json"))
                socket.close(1000, "restart")
            },
        )
        server.enqueue(upgrade { socket -> socket.send(Grants.fixture("event_log.json")) })

        client.events().test(timeout = FLOW_TIMEOUT) {
            assertIs<DaemonEvent.StatusChanged>(awaitItem())
            assertIs<DaemonEvent.Log>(awaitItem())
            cancelAndIgnoreRemainingEvents()
        }

        assertEquals(2, server.requestCount)
        assertEquals(1, shell.runs, "a closed socket keeps the grant")
    }

    @Test
    fun aRefusedUpgradeHandshakesAgain() = runTest {
        val tokens = ArrayDeque(listOf(Grants.TOKEN_A, Grants.TOKEN_B))
        shell.answer = { Grants.granted(SatsumaContract.DEFAULT_APP_PORT, tokens.removeFirst()) }
        server.enqueue(MockResponse(code = 401, body = Grants.fixture("rpc_response_unauthorized.json")))
        server.enqueue(upgrade { socket -> socket.send(Grants.fixture("event_log.json")) })

        client.events().test(timeout = FLOW_TIMEOUT) {
            assertIs<DaemonEvent.Log>(awaitItem())
            cancelAndIgnoreRemainingEvents()
        }

        assertEquals(2, shell.runs)
        server.takeRequest()
        assertEquals("Bearer ${Grants.TOKEN_B}", server.takeRequest().headers["Authorization"])
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
