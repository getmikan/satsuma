package org.getmikan.satsuma.feature.integration.tile

import android.os.Looper
import android.service.quicksettings.Tile
import java.time.Instant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.ApplicationScope
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.feature.integration.R
import org.junit.Test
import org.junit.runner.RunWith
import org.koin.core.context.startKoin
import org.koin.core.context.stopKoin
import org.koin.dsl.module
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class SatsumaTileServiceTest {
    private val api = FakeDaemonApi()

    @BeforeTest
    fun setUp() {
        api.status = DaemonStatus(state = DaemonState.RUNNING)
        // Unconfined: clicks and the shared event socket run at once, the main looper does the rest.
        val scope = CoroutineScope(Dispatchers.Unconfined)
        startKoin {
            modules(
                module {
                    single<SatsumaDaemonApi> { api }
                    single<Logger> { SilentLogger }
                    single(ApplicationScope) { scope }
                    single { DaemonRepository(api, scope, SilentLogger) }
                },
            )
        }
    }

    @AfterTest
    fun tearDown() {
        stopKoin()
    }

    private fun idle() = shadowOf(Looper.getMainLooper()).idle()

    private fun listeningTile(): SatsumaTileService {
        val service = Robolectric.buildService(SatsumaTileService::class.java).create().get()
        service.onStartListening()
        idle()
        return service
    }

    private fun SatsumaTileService.assertShows(tileState: Int, subtitle: Int) {
        assertEquals(tileState, qsTile.state)
        assertEquals(getString(subtitle), qsTile.subtitle)
    }

    @Test
    fun showsTheProxyState() {
        listeningTile().assertShows(Tile.STATE_ACTIVE, R.string.integration_tile_running)
    }

    @Test
    fun unavailableDaemonDisablesTheTile() {
        api.failures["status"] = SatsumaException.Unavailable(DaemonConnectionState.ModuleMissing)

        listeningTile().assertShows(Tile.STATE_UNAVAILABLE, R.string.integration_tile_unavailable)
    }

    @Test
    fun statusEventsUpdateTheTileWhileListening() {
        val service = listeningTile()

        api.eventFlow.tryEmit(DaemonEvent.StatusChanged(Instant.EPOCH, DaemonStatus(state = DaemonState.PAUSED)))
        idle()

        service.assertShows(Tile.STATE_ACTIVE, R.string.integration_tile_paused)
    }

    @Test
    fun clickOnAnUnlockedPhoneStopsARunningProxy() {
        val service = listeningTile()
        api.calls.clear()

        service.onClick()
        idle()

        assertEquals(listOf("status", "stop"), api.calls)
        service.assertShows(Tile.STATE_INACTIVE, R.string.integration_tile_stopped)
    }

    @Test
    fun stoppingFromTheLockScreenWaitsForUnlock() {
        val service = listeningTile()
        shadowOf(service).setLocked(true)
        api.calls.clear()

        service.onClick()
        idle()

        assertFalse(service.isLocked, "the stop must go through unlockAndRun")
        assertEquals(listOf("status", "stop"), api.calls)
    }

    @Test
    fun startingFromTheLockScreenNeedsNoUnlock() {
        api.status = DaemonStatus(state = DaemonState.STOPPED)
        val service = listeningTile()
        shadowOf(service).setLocked(true)
        api.calls.clear()

        service.onClick()
        idle()

        assertTrue(service.isLocked)
        assertEquals(listOf("status", "start"), api.calls)
        service.assertShows(Tile.STATE_ACTIVE, R.string.integration_tile_running)
    }

    @Test
    fun lockedClickNeverStopsAProxyThatStartedMeanwhile() {
        api.status = DaemonStatus(state = DaemonState.STOPPED)
        val service = listeningTile()
        shadowOf(service).setLocked(true)
        api.status = DaemonStatus(state = DaemonState.RUNNING)
        api.calls.clear()

        service.onClick()
        idle()

        assertTrue(service.isLocked)
        assertEquals(listOf("status"), api.calls)
        service.assertShows(Tile.STATE_ACTIVE, R.string.integration_tile_running)
    }
}
