package org.getmikan.satsuma.feature.profiles

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import java.net.InetAddress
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
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.ui.notice.Notice
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class ProfilesViewModelTest {
    private val api = FakeDaemonApi()
    private val server = MockWebServer()
    private lateinit var environment: ProfilesTestEnvironment

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        server.start(InetAddress.getByName("127.0.0.1"), 0)
        api.profiles["home"] = ProfileContent(ProfileInfo(id = "home", name = "Home", active = true), "proxies: []")
    }

    @AfterTest
    fun tearDown() {
        server.close()
        environment.database.close()
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): ProfilesViewModel {
        environment = ProfilesTestEnvironment(api, backgroundScope)
        val reader = ProfileFileReader(ApplicationProvider.getApplicationContext<Context>().contentResolver, environment.dispatchers)
        return ProfilesViewModel(environment.repository, environment.daemon, reader)
    }

    private suspend fun ReceiveTurbine<ProfilesUiState>.awaitUntil(predicate: (ProfilesUiState) -> Boolean): ProfilesUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun theDaemonProfilesAreListed() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val ready = assertIs<LoadState.Ready<List<ProfileItem>>>(awaitUntil { it.profiles is LoadState.Ready }.profiles)
            assertEquals(listOf("Home"), ready.value.map { it.name })
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aSubscriptionIsAddedFromItsLink() = runTest {
        server.enqueue(MockResponse(body = "proxies: []\n"))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.profiles is LoadState.Ready }
            viewModel.addSubscription(server.url("/sub/token").toString(), "Work", AutoUpdateChoice.DAILY)
            assertEquals(Notice.Done(R.string.profiles_added), awaitUntil { it.notice != null }.notice)
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue(api.profiles.values.any { it.info.name == "Work" })
    }

    @Test
    fun cleartextLinksAreRefusedBeforeAnyDownload() = runTest {
        val viewModel = viewModel()

        assertFalse(viewModel.isValidUrl("http://panel.example/sub"))
        viewModel.addSubscription("http://panel.example/sub", "", AutoUpdateChoice.DAILY)

        assertEquals(0, server.requestCount)
        assertFalse("putProfile" in api.calls)
    }

    @Test
    fun aRefusedActivationExplainsWhy() = runTest {
        api.failures["activateProfile"] = SatsumaException.Rpc(RpcErrorCodes.BUSY, "busy", null)
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.profiles is LoadState.Ready }
            viewModel.activate("home")
            val failed = awaitUntil { it.notice != null }
            assertEquals(Notice.Failure(AppError.Busy), failed.notice)
            assertTrue(failed.busy.isEmpty())
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun ruleLinesAreCheckedOneByOne() = runTest {
        val viewModel = viewModel()

        assertEquals(listOf(2), viewModel.invalidRuleLines("DOMAIN,a.example,DIRECT\nnot a rule\n\nMATCH,Proxy"))
        assertEquals(emptyList(), viewModel.invalidRuleLines(""))
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
