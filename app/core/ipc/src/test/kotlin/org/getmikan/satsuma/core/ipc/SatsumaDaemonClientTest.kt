package org.getmikan.satsuma.core.ipc

import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.long
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.Protocol
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.shell.RootShellException
import org.getmikan.satsuma.core.common.shell.ShellResult
import org.getmikan.satsuma.core.ipc.fake.FakeRootShell
import org.getmikan.satsuma.core.ipc.fake.Grants
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.SatsumaJson
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.testing.redirectedTo

class SatsumaDaemonClientTest {
    private val server = MockWebServer()
    private lateinit var shell: FakeRootShell
    private lateinit var client: SatsumaDaemonClient

    @BeforeTest
    fun setUp() {
        server.protocols = listOf(Protocol.H2_PRIOR_KNOWLEDGE)
        server.start(InetAddress.getByName("127.0.0.1"), 0)
        shell = FakeRootShell { Grants.granted(PORT) }
        client = newClient(server.port)
    }

    @AfterTest
    fun tearDown() {
        server.close()
    }

    /** The grant names the contract port; the sockets go to [listening], where the test server is. */
    private fun newClient(listening: Int) = SatsumaDaemonClient(
        rootShell = shell,
        rpcHttpClient = DaemonHttpClients.rpc().redirectedTo(listening),
        eventsHttpClient = DaemonHttpClients.events().redirectedTo(listening),
        clock = Grants.clock,
        logger = SilentLogger,
        dispatchers = AppDispatchers(io = Dispatchers.IO, default = Dispatchers.Default),
    )

    /** Answers the next request with a result whose id echoes the request id. */
    private fun enqueueResult(resultJson: String, id: Long) {
        server.enqueue(MockResponse(body = """{"jsonrpc":"2.0","id":$id,"result":$resultJson}"""))
    }

    private fun takeRpc() = server.takeRequest()

    @Test
    fun statusSendsAnAuthorizedJsonRpcRequestOverH2c() = runTest {
        enqueueResult(Grants.fixture("daemon_status.json"), id = 1)

        val status = client.status()

        assertEquals(DaemonState.RUNNING, status.state)
        assertEquals("home-sub", status.activeProfile?.id)
        val request = takeRpc()
        assertEquals("POST", request.method)
        assertEquals("/rpc", request.url.encodedPath)
        assertEquals("Bearer ${Grants.TOKEN_A}", request.headers["Authorization"])
        assertFalse(request.url.toString().contains(Grants.TOKEN_A), "the token never goes into the URL")
        val body = SatsumaJson.default.parseToJsonElement(request.body!!.utf8()).jsonObject
        assertEquals("daemon.status", body["method"]?.jsonPrimitive?.content)
        assertEquals(1L, body["id"]?.jsonPrimitive?.long)
        assertFalse("params" in body, "methods without params send none")
        assertIs<DaemonConnectionState.Connected>(client.connection.value)
        assertEquals(1, shell.runs)
    }

    @Test
    fun connectPublishesTheGrantPortAndReusesIt() = runTest {
        client.connect()

        val connected = assertIs<DaemonConnectionState.Connected>(client.connection.value)
        assertEquals(PORT, connected.port)
        client.connect()
        assertEquals(1, shell.runs, "a usable grant needs no second handshake")
    }

    @Test
    fun paramsAreSentAsTheContractNamesThem() = runTest {
        enqueueResult("""{"lines":[]}""", id = 1)

        client.tailLogs(LogSource.CITRUS, limit = 50)

        val params = SatsumaJson.default.parseToJsonElement(takeRpc().body!!.utf8()).jsonObject["params"]!!.jsonObject
        assertEquals("citrus", params["source"]?.jsonPrimitive?.content)
        assertEquals(50, params["limit"]?.jsonPrimitive?.int)
    }

    @Test
    fun daemonErrorsBecomeRpcExceptionsWithTheirData() = runTest {
        server.enqueue(
            MockResponse(
                body = """{"jsonrpc":"2.0","id":1,"error":{"code":-32021,"message":"config_invalid","data":{"output":"line 3: bad"}}}""",
            ),
        )

        val error = assertFailsWith<SatsumaException.Rpc> { client.putProfile("", "Home", "proxies: []") }

        assertEquals(RpcErrorCodes.CONFIG_INVALID, error.code)
        assertEquals("line 3: bad", error.data?.output)
    }

    @Test
    fun unauthorizedTriggersOneFreshHandshakeAndARetry() = runTest {
        val tokens = ArrayDeque(listOf(Grants.TOKEN_A, Grants.TOKEN_B))
        shell.answer = { Grants.granted(PORT, tokens.removeFirst()) }
        server.enqueue(MockResponse(code = 401, body = Grants.fixture("rpc_response_unauthorized.json")))
        enqueueResult("""{"ok":true}""", id = 2)

        client.flushDns()

        assertEquals(2, shell.runs)
        assertEquals("Bearer ${Grants.TOKEN_A}", takeRpc().headers["Authorization"])
        assertEquals("Bearer ${Grants.TOKEN_B}", takeRpc().headers["Authorization"])
        assertIs<DaemonConnectionState.Connected>(client.connection.value)
    }

    @Test
    fun aSecondUnauthorizedGivesUpAndStopsHandshaking() = runTest {
        server.enqueue(MockResponse(code = 401, body = Grants.fixture("rpc_response_unauthorized.json")))
        server.enqueue(MockResponse(code = 401, body = Grants.fixture("rpc_response_unauthorized.json")))

        val error = assertFailsWith<SatsumaException.Rpc> { client.flushDns() }

        assertEquals(RpcErrorCodes.UNAUTHORIZED, error.code)
        assertIs<DaemonConnectionState.Failed>(client.connection.value)
        assertFailsWith<SatsumaException.Unavailable> { client.flushDns() }
        assertEquals(2, shell.runs, "no su loop after the daemon keeps refusing")
    }

    @Test
    fun garbageAndMismatchedAnswersAreTransportErrors() = runTest {
        server.enqueue(MockResponse(body = "<html>not json</html>"))
        enqueueResult("""{"ok":true}""", id = 99)
        server.enqueue(MockResponse(body = """{"jsonrpc":"2.0","id":3}"""))
        // Unknown enum values fall back to defaults by contract; a wrong shape does not.
        enqueueResult("""{"daemon":"not an object"}""", id = 4)

        assertFailsWith<SatsumaException.Transport> { client.flushDns() }
        assertFailsWith<SatsumaException.Transport> { client.flushDns() }
        assertFailsWith<SatsumaException.Transport> { client.flushDns() }
        assertFailsWith<SatsumaException.Transport> { client.status() }
    }

    @Test
    fun deniedRootFailsFastUntilTheUserRetries() = runTest {
        shell.answer = { ShellResult(exitCode = 13, stdout = "", stderr = "Permission denied") }

        val error = assertFailsWith<SatsumaException.Unavailable> { client.status() }

        assertEquals(DaemonConnectionState.NoRoot, error.state)
        assertFailsWith<SatsumaException.Unavailable> { client.status() }
        assertEquals(1, shell.runs, "calls do not re-prompt for root on their own")
        shell.answer = { Grants.granted(PORT) }
        client.connect()
        assertIs<DaemonConnectionState.Connected>(client.connection.value)
    }

    @Test
    fun missingSuAndInvalidGrantsAreUnavailable() = runTest {
        shell.answer = { throw RootShellException.Unavailable(IOException("Cannot run program su")) }
        assertEquals(DaemonConnectionState.NoRoot, assertFailsWith<SatsumaException.Unavailable> { client.status() }.state)

        shell.answer = { ShellResult(exitCode = 0, stdout = Grants.line(port = 0), stderr = "") }
        client.connect()
        assertIs<DaemonConnectionState.Failed>(client.connection.value)
    }

    // SAT-002: any app can bind a port from 1024 up once satsumad is gone; a profile must never go there.
    @Test
    fun aGrantForAPortAnyAppCanBindIsNeverUsed() = runTest {
        shell.answer = { Grants.granted(SatsumaContract.PRIVILEGED_PORT_LIMIT) }

        val error = assertFailsWith<SatsumaException.Unavailable> { client.putProfile("", "Home", "proxies: []") }

        assertIs<DaemonConnectionState.Failed>(error.state)
        assertIs<DaemonConnectionState.Failed>(client.connection.value)
        assertEquals(0, server.requestCount)
    }

    @Test
    fun aDaemonThatStoppedListeningDropsTheGrant() = runTest {
        val closedPort = ServerSocket(0, 1, InetAddress.getByName("127.0.0.1")).use { it.localPort }
        client = newClient(closedPort)

        assertFailsWith<SatsumaException.Transport> { client.flushDns() }

        assertEquals(DaemonConnectionState.Disconnected, client.connection.value)
        shell.answer = { ShellResult(exitCode = 3, stdout = "", stderr = "") }
        assertEquals(DaemonConnectionState.DaemonNotRunning, assertFailsWith<SatsumaException.Unavailable> { client.flushDns() }.state)
    }

    @Test
    fun invalidArgumentsNeverReachTheDaemon() = runTest {
        assertFailsWith<IllegalArgumentException> { client.profile("../etc") }
        assertFailsWith<IllegalArgumentException> { client.tailLogs(LogSource.DAEMON, 0) }
        assertFailsWith<IllegalArgumentException> { client.setAgeKey("not-a-key") }
        assertEquals(0, server.requestCount)
    }

    private companion object {
        const val PORT = SatsumaContract.DEFAULT_APP_PORT
    }
}
