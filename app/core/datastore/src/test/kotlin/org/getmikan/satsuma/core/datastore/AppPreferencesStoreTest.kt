package org.getmikan.satsuma.core.datastore

import androidx.datastore.preferences.core.mutablePreferencesOf
import androidx.datastore.preferences.core.stringPreferencesKey
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.testing.InMemoryDataStore

class AppPreferencesStoreTest {
    @Test
    fun defaultsBeforeAnythingIsStored() = runTest {
        assertEquals(AppPreferences(), AppPreferencesStore(InMemoryDataStore()).preferences.first())
    }

    @Test
    fun changesAreStored() = runTest {
        val store = AppPreferencesStore(InMemoryDataStore())

        store.setThemeMode(ThemeMode.DARK)
        store.setDynamicColor(false)
        store.setShowSystemApps(true)
        store.setProxySortOrder(ProxySortOrder.DELAY)

        assertEquals(
            AppPreferences(themeMode = ThemeMode.DARK, dynamicColor = false, showSystemApps = true, proxySortOrder = ProxySortOrder.DELAY),
            store.preferences.first(),
        )
    }

    @Test
    fun unknownStoredValuesFallBackToDefaults() = runTest {
        val stored = mutablePreferencesOf(stringPreferencesKey("theme_mode") to "SEPIA")

        assertEquals(ThemeMode.SYSTEM, AppPreferencesStore(InMemoryDataStore(stored)).preferences.first().themeMode)
    }
}
