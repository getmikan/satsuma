package org.getmikan.satsuma.feature.settings

import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import java.time.Instant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.datastore.AppLanguageSwitcher
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.datastore.ThemeMode
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.CoreUpdateState
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.DaemonInfo
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.ProxyMode
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.ui.notice.Notice
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class SettingsViewModelTest {
    private val api = FakeDaemonApi()

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @AfterTest
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): SettingsViewModel {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        return SettingsViewModel(
            api = api,
            settings = SettingsRepository(api, daemon, backgroundScope, SilentLogger),
            daemon = daemon,
            preferences = AppPreferencesStore(InMemoryDataStore()),
            language = AppLanguageSwitcher(),
        )
    }

    private suspend fun ReceiveTurbine<SettingsUiState>.awaitUntil(predicate: (SettingsUiState) -> Boolean): SettingsUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun appPreferencesAreStored() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            viewModel.setThemeMode(ThemeMode.DARK)
            viewModel.setDynamicColor(false)
            val stored = awaitUntil { it.preferences.themeMode == ThemeMode.DARK && !it.preferences.dynamicColor }
            assertEquals(ThemeMode.DARK, stored.preferences.themeMode)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aDaemonSettingIsSavedWithItsRevision() = runTest {
        api.settings = api.settings.copy(revision = 4)
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.settings != null }
            viewModel.edit { it.copy(mode = ProxyMode.TUN) }
            assertEquals(ProxyMode.TUN, awaitUntil { it.settings?.mode == ProxyMode.TUN }.settings?.mode)
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(5L, api.settings.revision)
    }

    @Test
    fun onlyValidInterfaceListsReachTheDaemon() = runTest {
        val viewModel = viewModel()

        viewModel.setExcludedInterfaces(ListInput.parse("wlan0 not/valid", ContractPatterns.INTERFACE_PATTERN, max = 64))
        assertFalse("updateSettings" in api.calls)

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.settings != null }
            viewModel.setExcludedInterfaces(ListInput.parse("rmnet*, wlan1", ContractPatterns.INTERFACE_PATTERN, max = 64))
            awaitUntil { it.settings?.ipv6?.excludeIfaces == listOf("rmnet*", "wlan1") }
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun theAgeKeyGoesToTheDaemonOnlyWhenValid() = runTest {
        val viewModel = viewModel()
        val key = "AGE-SECRET-KEY-1" + "Q".repeat(58)

        viewModel.setAgeKey("AGE-SECRET-KEY-1short")
        assertFalse("setAgeKey" in api.calls)

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            assertEquals(false, awaitUntil { it.ageKeyConfigured != null }.ageKeyConfigured)
            viewModel.setAgeKey(key)
            val saved = awaitUntil { it.notice != null }
            assertEquals(Notice.Done(R.string.settings_age_key_saved), saved.notice)
            assertTrue(saved.toString().contains("AGE-SECRET-KEY").not(), "the key never enters the screen state")
            // satsumad announces its status after storing the key.
            api.eventFlow.subscriptionCount.first { it > 0 }
            api.eventFlow.emit(DaemonEvent.StatusChanged(Instant.EPOCH, api.status))
            awaitUntil { it.ageKeyConfigured == true }
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun theDaemonStatusTellsWhetherAKeyIsStored() = runTest {
        api.status = DaemonStatus(daemon = DaemonInfo(ageKeyConfigured = true))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            assertEquals(true, awaitUntil { it.ageKeyConfigured != null }.ageKeyConfigured)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun anUpdateShowsThatItStarted() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            viewModel.startUpdate(CoreUpdateTarget.GEO)
            assertEquals(CoreUpdateState.STARTED, awaitUntil { CoreUpdateTarget.GEO in it.updates }.updates.getValue(CoreUpdateTarget.GEO).state)
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue("updateCore" in api.calls)
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
