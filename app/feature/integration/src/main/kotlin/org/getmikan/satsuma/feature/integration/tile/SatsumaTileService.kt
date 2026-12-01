package org.getmikan.satsuma.feature.integration.tile

import android.service.quicksettings.TileService
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.ApplicationScope
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.feature.integration.proxyEngaged
import org.koin.core.component.KoinComponent
import org.koin.core.component.inject

/** Quick Settings tile: shows the proxy state and starts or stops the proxy. */
class SatsumaTileService : TileService(), KoinComponent {
    private val api: SatsumaDaemonApi by inject()
    private val daemon: DaemonRepository by inject()
    private val logger: Logger by inject()

    // Clicks run in the process-wide scope: closing the panel must not cancel a half-sent start.
    private val appScope: CoroutineScope by inject(ApplicationScope)
    private var listeningScope: CoroutineScope? = null

    @Volatile
    private var lastState: DaemonState? = null

    override fun onStartListening() {
        super.onStartListening()
        val scope = MainScope()
        listeningScope = scope
        scope.launch { refresh() }
        scope.launch { followStatus() }
    }

    override fun onStopListening() {
        listeningScope?.cancel()
        listeningScope = null
        super.onStopListening()
    }

    override fun onClick() {
        super.onClick()
        val locked = isLocked
        // Stopping from the lock screen would let anyone holding the phone drop the proxy, so a
        // click that may stop it (state running or unknown) waits for the user to unlock.
        val mayStop = lastState?.proxyEngaged() != false
        if (locked && mayStop) {
            unlockAndRun { launchToggle(allowStop = true) }
        } else {
            launchToggle(allowStop = !locked)
        }
    }

    private fun launchToggle(allowStop: Boolean) {
        appScope.launch {
            try {
                show(toggle(allowStop))
            } catch (e: SatsumaException) {
                logger.warn(TAG, "toggle failed (${e.describe()})")
                refresh()
            }
        }
    }

    /** Starts a stopped proxy; stops a running one only when [allowStop] (the device is unlocked). */
    private suspend fun toggle(allowStop: Boolean): DaemonStatus {
        val status = api.status()
        val engaged = status.state.proxyEngaged()
        if (engaged && !allowStop) return status
        render(TileAppearance.of(if (engaged) DaemonState.STOPPING else DaemonState.STARTING))
        return if (engaged) daemon.stop() else daemon.start()
    }

    private suspend fun refresh() {
        try {
            show(api.status())
        } catch (e: SatsumaException) {
            logger.warn(TAG, "status failed (${e.describe()})")
            lastState = null
            render(TileAppearance.UNAVAILABLE)
        }
    }

    /** The app's shared event socket stays open while the panel shows the tile. */
    private suspend fun followStatus() {
        daemon.events.filterIsInstance<DaemonEvent.StatusChanged>().collect { show(it.status) }
    }

    private suspend fun show(status: DaemonStatus) {
        lastState = status.state
        render(TileAppearance.of(status.state))
    }

    private suspend fun render(appearance: TileAppearance) = withContext(Dispatchers.Main.immediate) {
        // qsTile is only valid while the panel is listening; later results are dropped here and
        // the next onStartListening reads the state again.
        val tile = qsTile ?: return@withContext
        val subtitle = getString(appearance.subtitle)
        tile.state = appearance.tileState
        tile.subtitle = subtitle
        tile.stateDescription = subtitle
        tile.updateTile()
    }

    private fun SatsumaException.describe(): String =
        if (this is SatsumaException.Rpc) "rpc $code" else javaClass.simpleName

    private companion object {
        const val TAG = "Tile"
    }
}
