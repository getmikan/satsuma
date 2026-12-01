package org.getmikan.satsuma.feature.automation

import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import java.time.Instant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.model.AutomationSettings
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.HotspotInfo
import org.getmikan.satsuma.core.model.HotspotPolicy
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.PrivateDns
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.TrustedWifi
import org.getmikan.satsuma.core.model.WifiInfo
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcErrorData
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.ui.notice.Notice

@OptIn(ExperimentalCoroutinesApi::class)
class AutomationViewModelTest {
    private val home = WifiInfo(iface = "wlan0", ssid = "Home", bssid = "AA:BB:CC:00:11:22", defaultRoute = true)
    private val homeTrusted = TrustedWifi("Home", "aa:bb:cc:00:11:22", "")
    private val api = FakeDaemonApi()

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        api.settings = Settings(revision = 1)
        api.snapshot = NetworkSnapshot(wifi = home)
    }

    @AfterTest
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun TestScope.viewModel(): AutomationViewModel {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        return AutomationViewModel(api, daemon, SettingsRepository(api, daemon, backgroundScope, SilentLogger))
    }

    private suspend fun ReceiveTurbine<AutomationUiState>.awaitUntil(predicate: (AutomationUiState) -> Boolean): AutomationUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    /** Opens the screen, waits until the settings and the network are there, then runs [block]. */
    private fun screen(block: suspend ReceiveTurbine<AutomationUiState>.(AutomationViewModel, AutomationUiState) -> Unit) = runTest {
        val viewModel = viewModel()
        viewModel.state.test {
            val ready = awaitUntil { it.settings != null && it.network != null }
            block(viewModel, ready)
            cancelAndIgnoreRemainingEvents()
        }
    }

    private fun writes() = api.calls.count { it == "updateSettings" }

    @Test
    fun showsTheSettingsAndTheNetworkTheDaemonSees() {
        api.settings = Settings(revision = 3, automation = AutomationSettings(pauseOnTrustedWifi = true))

        screen { _, ready ->
            assertEquals(true, ready.settings?.automation?.pauseOnTrustedWifi)
            assertEquals(home, ready.currentWifi)
            assertFalse(ready.currentWifiTrusted)
        }
    }

    @Test
    fun aFailedNetworkReadIsRetried() = runTest {
        api.failures["networkSnapshot"] = SatsumaException.Transport("reset")
        val viewModel = viewModel()

        viewModel.state.test {
            awaitUntil { it.settings != null }
            api.failures.remove("networkSnapshot")
            assertEquals(home, awaitUntil { it.network != null }.currentWifi)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun networkEventsUpdateTheLiveHotspotList() = screen { _, _ ->
        api.eventFlow.subscriptionCount.first { it > 0 }
        val hotspot = HotspotInfo(active = true, ifaces = listOf("ap0"), cidrs = listOf("192.168.43.1/24"))

        api.eventFlow.emit(DaemonEvent.NetworkChanged(Instant.EPOCH, NetworkSnapshot(hotspot = hotspot)))

        val state = awaitUntil { it.network?.hotspot?.active == true }
        assertEquals(hotspot, state.network?.hotspot)
        assertNull(state.currentWifi)
    }

    @Test
    fun droppedEventsMakeTheScreenReadTheNetworkAgain() = screen { _, _ ->
        api.eventFlow.subscriptionCount.first { it > 0 }
        api.snapshot = NetworkSnapshot()

        api.eventFlow.emit(DaemonEvent.EventsDropped(Instant.EPOCH, 3))

        assertNull(awaitUntil { it.network?.wifi == null }.currentWifi)
    }

    @Test
    fun settingsSavedByAnotherClientShowUp() = screen { _, _ ->
        api.eventFlow.subscriptionCount.first { it > 0 }

        api.eventFlow.emit(DaemonEvent.SettingsChanged(Instant.EPOCH, Settings(revision = 9, trustedWifi = listOf(homeTrusted))))

        assertTrue(awaitUntil { it.trustedWifi.isNotEmpty() }.currentWifiTrusted)
    }

    @Test
    fun addsTheNetworkTheDaemonSeesNowWithALowerCaseBssid() = screen { viewModel, _ ->
        viewModel.addCurrentNetwork()

        val added = awaitUntil { it.notice != null && it.currentWifiTrusted }
        assertEquals(Notice.Done(R.string.automation_network_added), added.notice)
        assertEquals(listOf(homeTrusted), api.settings.trustedWifi)
    }

    @Test
    fun withoutWifiNothingIsAdded() {
        api.snapshot = NetworkSnapshot()

        screen { viewModel, _ ->
            viewModel.addCurrentNetwork()

            assertEquals(Notice.Done(R.string.automation_no_wifi), awaitUntil { it.notice != null }.notice)
            assertEquals(0, writes())
        }
    }

    @Test
    fun aNetworkWithAHiddenBssidIsNotTrusted() {
        api.snapshot = NetworkSnapshot(wifi = home.copy(bssid = "02:00:00:00:00:00"))

        screen { viewModel, _ ->
            viewModel.addCurrentNetwork()

            assertEquals(Notice.Done(R.string.automation_invalid_bssid), awaitUntil { it.notice != null }.notice)
            assertEquals(0, writes())
        }
    }

    @Test
    fun aTrustedNetworkIsNotWrittenAgain() {
        api.settings = Settings(revision = 1, trustedWifi = listOf(homeTrusted))

        screen { viewModel, _ ->
            viewModel.addCurrentNetwork()

            assertEquals(Notice.Done(R.string.automation_duplicate_network), awaitUntil { it.notice != null }.notice)
            assertEquals(0, writes())
        }
    }

    @Test
    fun aFullListRefusesAnotherNetwork() {
        val full = List(ContractPatterns.MAX_TRUSTED_WIFI) { TrustedWifi("net$it", "00:00:00:00:01:%02x".format(it), "") }
        api.settings = Settings(revision = 1, trustedWifi = full)

        screen { viewModel, _ ->
            viewModel.addCurrentNetwork()

            assertEquals(Notice.Done(R.string.automation_limit_reached), awaitUntil { it.notice != null }.notice)
            assertEquals(0, writes())
        }
    }

    @Test
    fun renamesAndRemovesByNetworkIdentity() {
        val office = TrustedWifi("Office", "00:11:22:33:44:55", "Office")
        api.settings = Settings(revision = 1, trustedWifi = listOf(office, homeTrusted))

        screen { viewModel, _ ->
            viewModel.renameTrustedWifi(homeTrusted, "  Flat  ")
            awaitUntil { state -> state.trustedWifi.any { it.label == "Flat" } }

            viewModel.removeTrustedWifi(homeTrusted)

            assertEquals(listOf(office), awaitUntil { it.trustedWifi.size == 1 }.trustedWifi)
            assertEquals(listOf(office), api.settings.trustedWifi)
        }
    }

    @Test
    fun anOverlongLabelIsRefusedWithoutWriting() {
        api.settings = Settings(revision = 1, trustedWifi = listOf(homeTrusted))

        screen { viewModel, _ ->
            viewModel.renameTrustedWifi(homeTrusted, "x".repeat(ContractPatterns.MAX_LABEL_LENGTH + 1))

            assertEquals(Notice.Done(R.string.automation_label_too_long), awaitUntil { it.notice != null }.notice)
            assertEquals(0, writes())
        }
    }

    @Test
    fun switchesAreWrittenToTheirSettings() = screen { viewModel, _ ->
        viewModel.setPauseOnTrustedWifi(true)
        viewModel.setHotspotPolicy(HotspotPolicy.PROXY)
        viewModel.setRejectDot853(false)

        val saved = awaitUntil { it.settings?.dns?.rejectDot853 == false && !it.saving }.settings
        assertEquals(true, saved?.automation?.pauseOnTrustedWifi)
        assertEquals(HotspotPolicy.PROXY, saved?.hotspot?.policy)
    }

    @Test
    fun unchangedSettingsAreNotWritten() = screen { viewModel, _ ->
        viewModel.setHotspotPolicy(HotspotPolicy.BYPASS)
        viewModel.removeTrustedWifi(homeTrusted)

        assertFalse(viewModel.state.value.saving)
        assertEquals(0, writes())
    }

    @Test
    fun aLostRaceIsRetriedOnTopOfTheOtherClientsChange() = screen { viewModel, _ ->
        var races = 2
        api.beforeSettingsUpdate = {
            if (races-- > 0) {
                val current = api.settings
                api.settings = current.copy(revision = current.revision + 1, automation = AutomationSettings(pauseOnTrustedWifi = true))
            }
        }

        viewModel.setRejectDot853(false)

        awaitUntil { it.settings?.dns?.rejectDot853 == false }
        assertTrue(api.settings.automation.pauseOnTrustedWifi, "the other client's change survives")
        assertEquals(3, writes())
    }

    @Test
    fun endlessConflictsGiveUpWithAMessage() = screen { viewModel, _ ->
        api.beforeSettingsUpdate = { api.settings = api.settings.copy(revision = api.settings.revision + 1) }

        viewModel.setRejectDot853(false)

        assertEquals(Notice.Failure(AppError.Conflict), awaitUntil { it.notice != null }.notice)
        assertEquals(3, writes())
    }

    @Test
    fun otherDaemonErrorsAreNotRetried() = screen { viewModel, _ ->
        api.failures["updateSettings"] = SatsumaException.Rpc(RpcErrorCodes.INVALID_PARAMS, "invalid", RpcErrorData(reason = "trusted_wifi"))

        viewModel.setRejectDot853(false)

        assertEquals(Notice.Failure(AppError.InvalidParams("trusted_wifi")), awaitUntil { it.notice != null }.notice)
        assertEquals(1, writes())
    }

    @Test
    fun strictPrivateDnsIsFlagged() {
        api.snapshot = NetworkSnapshot(privateDns = PrivateDns(PrivateDnsMode.HOSTNAME, "dns.example"))

        screen { _, ready -> assertTrue(ready.privateDnsStrict) }
    }
}
