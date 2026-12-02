package org.getmikan.satsuma.feature.proxies

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import java.net.InetAddress
import java.util.concurrent.CopyOnWriteArrayList
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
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
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.proxies.ProxiesRepository
import org.getmikan.satsuma.core.data.proxies.ProxyOverview
import org.getmikan.satsuma.core.database.SatsumaDatabase
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.CitrusInfo
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ProfileRef
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.testing.redirectedTo
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class ProxiesViewModelTest {
    private val api = FakeDaemonApi()
    private val controller = MockWebServer()
    private val requests = CopyOnWriteArrayList<String>()
    private lateinit var database: SatsumaDatabase

    /** A Citrus controller with one selector group and two nodes. */
    private val citrus = object : Dispatcher() {
        override fun dispatch(request: RecordedRequest): MockResponse {
            requests += "${request.method} ${request.url.encodedPath}"
            return when ("${request.method} ${request.url.encodedPath}") {
                "GET /proxies" -> MockResponse(body = PROXIES)
                "GET /configs" -> MockResponse(body = """{"mode":"rule"}""")
                "PUT /proxies/Proxy" -> MockResponse(code = 204)
                "GET /group/Proxy/delay" -> MockResponse(body = """{"nl-1":42}""")
                else -> MockResponse(code = 404, body = """{"message":"Resource not found"}""")
            }
        }
    }

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        controller.dispatcher = citrus
        controller.start(InetAddress.getByName("127.0.0.1"), 0)
        api.credentials = CitrusCredentials(controllerUrl = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}", secret = "secret-not-real")
        api.status = DaemonStatus(
            state = DaemonState.RUNNING,
            citrus = CitrusInfo(running = true, ready = true, pid = 4290),
            activeProfile = ProfileRef(id = "home", name = "Home"),
        )
        database = Room.inMemoryDatabaseBuilder(ApplicationProvider.getApplicationContext<Context>(), SatsumaDatabase::class.java)
            .allowMainThreadQueries()
            .build()
    }

    @AfterTest
    fun tearDown() {
        controller.close()
        database.close()
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): ProxiesViewModel {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        val client = CitrusApiClient(
            api,
            CitrusHttpClients.rest().redirectedTo(controller.port),
            CitrusHttpClients.sockets().redirectedTo(controller.port),
            AppDispatchers(Dispatchers.IO, Dispatchers.Default),
            SilentLogger,
        )
        val repository = ProxiesRepository(
            client,
            api,
            daemon,
            database.profileDao(),
            database.selectedNodeDao(),
            AppDispatchers(Dispatchers.IO, Dispatchers.Default),
            SilentLogger,
        )
        return ProxiesViewModel(repository, daemon, AppPreferencesStore(InMemoryDataStore()))
    }

    private suspend fun ReceiveTurbine<ProxiesUiState>.awaitUntil(predicate: (ProxiesUiState) -> Boolean): ProxiesUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun groupsLoadOnceTheCoreRuns() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val overview = assertIs<LoadState.Ready<ProxyOverview>>(awaitUntil { it.overview is LoadState.Ready }.overview).value
            assertEquals(listOf("Proxy"), overview.groups.map { it.name })
            assertEquals("nl-1", overview.groups.single().now)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aChosenNodeIsRememberedForTheActiveProfile() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val overview = assertIs<LoadState.Ready<ProxyOverview>>(awaitUntil { it.overview is LoadState.Ready }.overview).value
            viewModel.select(overview.groups.single(), "de-1")
            awaitUntil { it.busyGroups.isEmpty() && "PUT /proxies/Proxy" in requests }
            cancelAndIgnoreRemainingEvents()
        }
        val remembered = database.selectedNodeDao().forProfile("home")
        assertEquals(listOf("Proxy" to "de-1"), remembered.map { it.groupName to it.nodeName })
    }

    @Test
    fun aDelayTestShowsTheFreshDelays() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val overview = assertIs<LoadState.Ready<ProxyOverview>>(awaitUntil { it.overview is LoadState.Ready }.overview).value
            viewModel.testGroup(overview.groups.single())
            val tested = awaitUntil { it.testedDelays.isNotEmpty() }
            assertEquals(mapOf("nl-1" to 42, "de-1" to null), tested.testedDelays)
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue("GET /group/Proxy/delay" in requests)
    }

    @Test
    fun aStoppedCoreShowsTheGroupsOfTheActiveProfile() = runTest {
        api.status = api.status.copy(state = DaemonState.STOPPED, citrus = CitrusInfo())
        api.profiles["home"] = ProfileContent(ProfileInfo(id = "home", name = "Home"), PROFILE)
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val state = awaitUntil { it.overview is LoadState.Ready }
            assertFalse(state.coreRunning)
            assertEquals("Home", state.activeProfileName)
            val group = assertIs<LoadState.Ready<ProxyOverview>>(state.overview).value.groups.single()
            assertEquals("Proxy", group.name)
            assertEquals("nl-1", group.now)
            assertEquals(listOf("nl-1", "de-1"), group.members.map { it.name })
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue(requests.isEmpty(), "a stopped core is not asked: $requests")
    }

    @Test
    fun aNodeChosenWhileTheCoreIsStoppedWaitsForItsStart() = runTest {
        api.status = api.status.copy(state = DaemonState.STOPPED, citrus = CitrusInfo())
        api.profiles["home"] = ProfileContent(ProfileInfo(id = "home", name = "Home"), PROFILE)
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val overview = assertIs<LoadState.Ready<ProxyOverview>>(awaitUntil { it.overview is LoadState.Ready }.overview).value
            viewModel.select(overview.groups.single(), "de-1")
            awaitUntil { state -> (state.overview as? LoadState.Ready)?.value?.groups?.single()?.now == "de-1" }
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(listOf("Proxy" to "de-1"), database.selectedNodeDao().forProfile("home").map { it.groupName to it.nodeName })
        assertTrue(requests.isEmpty(), "a stopped core is not asked: $requests")
    }

    private companion object {
        // Placeholder servers and ids.
        val PROFILE = """
            proxies:
              - {name: nl-1, type: vless, server: nl.example.com, port: 443, uuid: 00000000-0000-4000-8000-000000000000, network: xhttp}
              - {name: de-1, type: trojan, server: de.example.com, port: 443, password: placeholder}
            proxy-groups:
              - {name: Proxy, type: select, proxies: [nl-1, de-1]}
            rules:
              - MATCH,Proxy
        """.trimIndent()

        val PROXIES = """
            {"proxies":{
              "GLOBAL":{"name":"GLOBAL","type":"Selector","now":"Proxy","all":["Proxy"]},
              "Proxy":{"name":"Proxy","type":"Selector","now":"nl-1","all":["nl-1","de-1"]},
              "nl-1":{"name":"nl-1","type":"Vless","history":[{"delay":80}]},
              "de-1":{"name":"de-1","type":"Trojan","history":[]}
            }}
        """.trimIndent()
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
