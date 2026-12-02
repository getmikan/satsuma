package org.getmikan.satsuma.feature.telemetry

import androidx.lifecycle.viewModelScope
import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import java.net.InetAddress
import java.time.Instant
import java.util.concurrent.CopyOnWriteArrayList
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.job
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import mockwebserver3.Dispatcher
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import mockwebserver3.RecordedRequest
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.CitrusHttpClients
import org.getmikan.satsuma.core.citrus.model.CitrusRule
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.CitrusInfo
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.testing.redirectedTo
import org.getmikan.satsuma.core.ui.notice.Notice

@OptIn(ExperimentalCoroutinesApi::class)
class TelemetryViewModelTest {
    private val api = FakeDaemonApi()
    private val controller = MockWebServer()
    private val requests = CopyOnWriteArrayList<String>()
    private val viewModels = CopyOnWriteArrayList<TelemetryViewModel>()

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        controller.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val call = "${request.method} ${request.url.encodedPath}"
                requests += call
                return when (call) {
                    "GET /rules" -> MockResponse(body = """{"rules":[{"index":0,"type":"DomainSuffix","payload":"bank.example","proxy":"DIRECT","extra":{"hitCount":3}}]}""")
                    "GET /version" -> MockResponse(body = """{"version":"v1.0.0","core":"citrus"}""")
                    "DELETE /connections" -> MockResponse(code = 204)
                    else -> MockResponse(code = 404, body = """{"message":"Resource not found"}""")
                }
            }
        }
        controller.start(InetAddress.getByName("127.0.0.1"), 0)
        api.credentials = CitrusCredentials(controllerUrl = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}", secret = "secret-not-real")
        api.status = DaemonStatus(citrus = CitrusInfo(running = true, ready = true, pid = 7))
    }

    @AfterTest
    fun tearDown() {
        // A request still in flight (the core version after the rules) would come back to a main
        // dispatcher already reset and fail the next test: let it end while main is still set.
        runBlocking { viewModels.forEach { it.viewModelScope.coroutineContext.job.cancelAndJoin() } }
        controller.close()
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): TelemetryViewModel {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        val citrus = CitrusApiClient(
            api,
            CitrusHttpClients.rest().redirectedTo(controller.port),
            CitrusHttpClients.sockets().redirectedTo(controller.port),
            AppDispatchers(Dispatchers.IO, Dispatchers.Default),
            SilentLogger,
        )
        return TelemetryViewModel(TelemetryRepository(citrus, api, daemon), daemon).also(viewModels::add)
    }

    private suspend fun ReceiveTurbine<TelemetryUiState>.awaitUntil(predicate: (TelemetryUiState) -> Boolean): TelemetryUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun daemonLogsStartWithTheTailAndFollowLiveLines() = runTest {
        api.logs = listOf(
            LogLine(time = Instant.EPOCH, level = LogLevel.DEBUG, source = LogSource.DAEMON, message = "noise"),
            LogLine(time = Instant.EPOCH, level = LogLevel.INFO, source = LogSource.DAEMON, message = "started"),
        )
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            viewModel.selectTab(TelemetryTab.LOGS)
            assertEquals(listOf("started"), awaitUntil { it.logs.isNotEmpty() }.logs.map { it.message }, "debug is below the default level")
            // The shared daemon socket subscribes asynchronously; an event before that would be lost.
            api.eventFlow.subscriptionCount.first { it > 0 }
            api.eventFlow.emit(DaemonEvent.Log(Instant.EPOCH, LogLine(level = LogLevel.ERROR, source = LogSource.DAEMON, message = "failed")))
            assertEquals(listOf("started", "failed"), awaitUntil { it.logs.size == 2 }.logs.map { it.message })
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun rulesComeWithTheCoreVersion() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            viewModel.selectTab(TelemetryTab.RULES)
            val ready = awaitUntil { it.rules is LoadState.Ready && it.coreVersion != null }
            assertEquals(listOf("bank.example"), assertIs<LoadState.Ready<List<CitrusRule>>>(ready.rules).value.map { it.payload })
            assertEquals("citrus", ready.coreVersion?.core)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun closingAllConnectionsSaysSo() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            viewModel.selectTab(TelemetryTab.RULES)
            viewModel.closeAllConnections()
            assertEquals(Notice.Done(R.string.telemetry_connections_closed), awaitUntil { it.notice != null }.notice)
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue("DELETE /connections" in requests)
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
