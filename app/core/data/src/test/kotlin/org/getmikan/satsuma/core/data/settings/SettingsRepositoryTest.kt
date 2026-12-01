package org.getmikan.satsuma.core.data.settings

import app.cash.turbine.test
import java.time.Instant
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.model.ProxyMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcErrorData
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger

class SettingsRepositoryTest {
    private val api = FakeDaemonApi()

    private fun TestScope.repository(): SettingsRepository {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        return SettingsRepository(api, daemon, backgroundScope, SilentLogger)
    }

    private fun conflict() = SatsumaException.Rpc(RpcErrorCodes.CONFLICT, "conflict", RpcErrorData(revision = 0))

    @Test
    fun aConflictRereadsTheSettingsAndAppliesTheChangeAgain() = runTest {
        api.settings = Settings(revision = 5)
        val attemptedRevisions = mutableListOf<Long>()
        api.beforeSettingsUpdate = { attempt ->
            attemptedRevisions += attempt.revision
            if (attemptedRevisions.size == 1) {
                api.settings = api.settings.copy(revision = 6, mode = ProxyMode.TUN)
                throw conflict()
            }
        }

        val saved = repository().update { it.copy(autostart = true) }

        assertTrue(saved.autostart)
        assertEquals(ProxyMode.TUN, saved.mode, "the change made elsewhere survives")
        assertEquals(listOf(5L, 6L), attemptedRevisions)
    }

    @Test
    fun theRevisionIsNeverTakenFromTheTransform() = runTest {
        api.settings = Settings(revision = 7)

        repository().update { it.copy(revision = 99, autostart = true) }

        assertEquals(7L, api.writtenSettings.single().revision)
    }

    @Test
    fun itGivesUpAfterThreeConflicts() = runTest {
        var attempts = 0
        api.beforeSettingsUpdate = {
            attempts++
            throw conflict()
        }

        val error = assertFailsWith<SatsumaException.Rpc> { repository().update { it.copy(autostart = true) } }

        assertEquals(RpcErrorCodes.CONFLICT, error.code)
        assertEquals(3, attempts)
    }

    @Test
    fun otherErrorsAreNotRetried() = runTest {
        var attempts = 0
        api.beforeSettingsUpdate = {
            attempts++
            throw SatsumaException.Rpc(RpcErrorCodes.INVALID_PARAMS, "invalid", RpcErrorData(reason = "ipv6.exclude_ifaces"))
        }

        assertFailsWith<SatsumaException.Rpc> { repository().update { it.copy(autostart = true) } }

        assertEquals(1, attempts)
    }

    @Test
    fun anUnchangedResultIsNotWritten() = runTest {
        api.settings = Settings(revision = 3, autostart = true)

        val result = repository().update { it.copy(autostart = true) }

        assertEquals(api.settings, result)
        assertEquals(emptyList(), api.writtenSettings)
    }

    @Test
    fun droppedEventsMakeItReadTheSettingsAgain() = runTest {
        api.settings = Settings(revision = 1)
        val repository = repository()

        repository.settings.test {
            assertNull(awaitItem())
            assertEquals(1L, awaitItem()?.revision)
            api.eventFlow.subscriptionCount.first { it > 0 }
            api.settings = Settings(revision = 2, autostart = true)
            api.eventFlow.emit(DaemonEvent.EventsDropped(Instant.EPOCH, 3))
            assertEquals(2L, awaitItem()?.revision)
            cancelAndIgnoreRemainingEvents()
        }
    }
}
