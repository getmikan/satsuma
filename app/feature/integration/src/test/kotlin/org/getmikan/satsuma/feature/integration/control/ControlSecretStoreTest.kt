package org.getmikan.satsuma.feature.integration.control

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.Preferences
import java.io.File
import java.io.IOException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNotEquals
import kotlin.test.assertNull
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.job
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.junit.Rule
import org.junit.rules.TemporaryFolder

class ControlSecretStoreTest {
    @get:Rule
    val folder = TemporaryFolder()

    private suspend fun <T> withFileStore(file: File, block: suspend (ControlSecretStore) -> T): T {
        val scope = CoroutineScope(Dispatchers.IO + Job())
        try {
            return block(ControlSecretStore(PreferenceDataStoreFactory.create(scope = scope) { file }, SilentLogger))
        } finally {
            // DataStore allows one live instance per file; the next one may open it only after this stops.
            scope.coroutineContext.job.cancelAndJoin()
        }
    }

    // One write per file: DataStore replaces the file by renaming, which a Windows host refuses
    // while the target exists; Android and the Linux CI do not have that limit.
    @Test
    fun secretIsCreatedOnceAndSurvivesARestart() = runTest {
        val file = File(folder.root, "integration.preferences_pb")

        val created = withFileStore(file) { store ->
            assertNull(store.current())
            store.ensure().also { assertEquals(it, store.ensure()) }
        }

        assertEquals(created, withFileStore(file) { it.current() })
    }

    @Test
    fun regenerateReplacesTheSecret() = runTest {
        val store = ControlSecretStore(InMemoryDataStore(), SilentLogger)
        val old = store.ensure()

        val fresh = store.regenerate()

        assertNotEquals(old, fresh)
        assertEquals(fresh, store.current())
        assertEquals(fresh, store.ensure())
    }

    @Test
    fun unreadableStoreMeansNoSecret() = runTest {
        val broken = object : DataStore<Preferences> {
            override val data: Flow<Preferences> = flow { throw IOException("disk") }

            override suspend fun updateData(transform: suspend (t: Preferences) -> Preferences): Preferences =
                throw IOException("disk")
        }

        assertNull(ControlSecretStore(broken, SilentLogger).current())
    }
}
