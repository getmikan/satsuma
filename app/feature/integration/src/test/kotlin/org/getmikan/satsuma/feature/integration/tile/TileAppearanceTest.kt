package org.getmikan.satsuma.feature.integration.tile

import android.service.quicksettings.Tile
import kotlin.test.Test
import kotlin.test.assertEquals
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.feature.integration.wireName

class TileAppearanceTest {
    @Test
    fun tileIsActiveWhileTheUserHasTheProxyOn() {
        val active = DaemonState.entries.filter { TileAppearance.of(it).tileState == Tile.STATE_ACTIVE }

        assertEquals(
            listOf(DaemonState.STARTING, DaemonState.RUNNING, DaemonState.RESTARTING, DaemonState.PAUSED, DaemonState.FAILSAFE),
            active,
        )
    }

    @Test
    fun everyStateHasItsOwnSubtitle() {
        val subtitles = DaemonState.entries.map { TileAppearance.of(it).subtitle } + TileAppearance.UNAVAILABLE.subtitle

        assertEquals(subtitles.size, subtitles.toSet().size)
    }

    @Test
    fun unavailableTileCannotBeClicked() {
        assertEquals(Tile.STATE_UNAVAILABLE, TileAppearance.UNAVAILABLE.tileState)
    }

    @Test
    fun wireNamesFollowTheContract() {
        assertEquals(
            listOf("stopped", "starting", "running", "restarting", "paused", "failsafe", "stopping"),
            DaemonState.entries.map { it.wireName() },
        )
    }
}
