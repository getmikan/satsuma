package org.getmikan.satsuma.feature.apps

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.apps.AppsRepository
import org.getmikan.satsuma.core.data.apps.InstalledAppInfo
import org.getmikan.satsuma.core.data.apps.UserProfiles
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.model.AppRef
import org.getmikan.satsuma.core.model.InstalledPackage
import org.getmikan.satsuma.core.model.LockedApp
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.PrivateDns
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.SplitMode
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class AppsViewModelTest {
    private val api = FakeDaemonApi()

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        api.packages = listOf(
            InstalledPackage(packageName = "org.telegram.messenger", appId = 10_245, users = listOf(0, 10)),
            InstalledPackage(packageName = "com.android.phone", appId = 1_001, users = listOf(0), system = true),
        )
    }

    @AfterTest
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): AppsViewModel {
        val context = ApplicationProvider.getApplicationContext<Context>()
        val dispatchers = AppDispatchers(Dispatchers.IO, Dispatchers.Default)
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        val profiles = UserProfiles(context)
        val appInfo = InstalledAppInfo(context, profiles, dispatchers)
        return AppsViewModel(
            apps = AppsRepository(api, appInfo, profiles, dispatchers),
            appInfo = appInfo,
            settings = SettingsRepository(api, daemon, backgroundScope, SilentLogger),
            daemon = daemon,
            preferences = AppPreferencesStore(InMemoryDataStore()),
        )
    }

    private suspend fun ReceiveTurbine<AppsUiState>.awaitUntil(predicate: (AppsUiState) -> Boolean): AppsUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    private fun AppsUiState.packagesByUser(): Map<Int, List<String>> =
        assertIs<LoadState.Ready<List<AppSection>>>(sections).value.associate { section -> section.userId to section.rows.map { it.entry.packageName } }

    @Test
    fun appsAreGroupedByUserWithoutSystemApps() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val ready = awaitUntil { it.sections is LoadState.Ready }
            assertEquals(mapOf(0 to listOf("org.telegram.messenger"), 10 to listOf("org.telegram.messenger")), ready.packagesByUser())
            viewModel.setShowSystem(true)
            assertEquals(listOf("com.android.phone", "org.telegram.messenger"), awaitUntil { it.showSystem }.packagesByUser().getValue(0).sorted())
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun splitTunnelingWritesTheAppOfThatUser() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val ready = awaitUntil { it.sections is LoadState.Ready }
            val workTelegram = assertIs<LoadState.Ready<List<AppSection>>>(ready.sections).value.first { it.userId == 10 }.rows.single().entry
            viewModel.setSplitMode(SplitMode.INCLUDE)
            awaitUntil { it.splitMode == SplitMode.INCLUDE }
            viewModel.setSplit(workTelegram, selected = true)
            awaitUntil { state -> (state.sections as? LoadState.Ready)?.value?.any { section -> section.rows.any { it.split } } == true }
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(SplitMode.INCLUDE, api.settings.split.mode)
        assertEquals(listOf(AppRef("org.telegram.messenger", 10)), api.settings.split.apps)
    }

    @Test
    fun lockingAnAppAndAllowingItAtHome() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            val ready = awaitUntil { it.sections is LoadState.Ready }
            val telegram = assertIs<LoadState.Ready<List<AppSection>>>(ready.sections).value.first { it.userId == 0 }.rows.single().entry
            viewModel.setLocked(telegram, locked = true)
            awaitUntil { it.guard.locked.isNotEmpty() }
            viewModel.setTrustedHome(telegram, allowed = true)
            awaitUntil { state -> state.guard.locked.any { it.allowTrustedHome } }
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(listOf(LockedApp("org.telegram.messenger", 0, allowTrustedHome = true)), api.settings.guard.locked)
    }

    // SAT-004: with a provider hostname, Private DNS carries locked apps' lookups past the proxy.
    @Test
    fun privateDnsWithAProviderHostnameIsFlagged() = runTest {
        api.snapshot = NetworkSnapshot(privateDns = PrivateDns(PrivateDnsMode.HOSTNAME, "dns.example"))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.privateDnsBypass }
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun automaticPrivateDnsIsNotFlagged() = runTest {
        api.snapshot = NetworkSnapshot(privateDns = PrivateDns(PrivateDnsMode.OPPORTUNISTIC))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            assertFalse(awaitUntil { it.sections is LoadState.Ready }.privateDnsBypass)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aChosenSystemAppStaysVisible() = runTest {
        api.settings = api.settings.copy(split = api.settings.split.copy(mode = SplitMode.EXCLUDE, apps = listOf(AppRef("com.android.phone", 0))))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            assertEquals(listOf("com.android.phone", "org.telegram.messenger"), awaitUntil { it.sections is LoadState.Ready }.packagesByUser().getValue(0).sorted())
            cancelAndIgnoreRemainingEvents()
        }
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
