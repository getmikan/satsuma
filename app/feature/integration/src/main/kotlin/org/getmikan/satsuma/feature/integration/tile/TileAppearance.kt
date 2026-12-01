package org.getmikan.satsuma.feature.integration.tile

import android.service.quicksettings.Tile
import androidx.annotation.StringRes
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.feature.integration.R
import org.getmikan.satsuma.feature.integration.proxyEngaged

/** What the Quick Settings tile shows for one daemon state. */
internal data class TileAppearance(val tileState: Int, @param:StringRes val subtitle: Int) {
    companion object {
        /** No root, no module or the daemon does not answer: the tile cannot do anything. */
        val UNAVAILABLE = TileAppearance(Tile.STATE_UNAVAILABLE, R.string.integration_tile_unavailable)

        fun of(state: DaemonState) = TileAppearance(
            tileState = if (state.proxyEngaged()) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE,
            subtitle = subtitleOf(state),
        )

        private fun subtitleOf(state: DaemonState): Int = when (state) {
            DaemonState.RUNNING -> R.string.integration_tile_running
            DaemonState.STARTING -> R.string.integration_tile_starting
            DaemonState.RESTARTING -> R.string.integration_tile_restarting
            DaemonState.PAUSED -> R.string.integration_tile_paused
            DaemonState.FAILSAFE -> R.string.integration_tile_failsafe
            DaemonState.STOPPING -> R.string.integration_tile_stopping
            DaemonState.STOPPED -> R.string.integration_tile_stopped
        }
    }
}
