package org.getmikan.satsuma.core.data.daemon

import app.cash.turbine.test
import java.time.Instant
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger

class DaemonRepositoryTest {
    private val api = FakeDaemonApi()

    @Test
    fun droppedEventsMakeItReadTheStatusAgain() = runTest {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)

        daemon.status.test {
            assertNull(awaitItem())
            assertEquals(DaemonState.STOPPED, awaitItem()?.state)
            api.eventFlow.subscriptionCount.first { it > 0 }
            api.status = DaemonStatus(state = DaemonState.RUNNING)
            api.eventFlow.emit(DaemonEvent.EventsDropped(Instant.EPOCH, 2))
            assertEquals(DaemonState.RUNNING, awaitItem()?.state)
            cancelAndIgnoreRemainingEvents()
        }
    }
}
