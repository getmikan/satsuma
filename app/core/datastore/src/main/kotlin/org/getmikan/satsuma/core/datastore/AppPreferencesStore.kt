package org.getmikan.satsuma.core.datastore

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

/** [AppPreferences] in a Preferences DataStore; unknown stored values fall back to the defaults. */
class AppPreferencesStore(private val dataStore: DataStore<Preferences>) {

    val preferences: Flow<AppPreferences> = dataStore.data.map { stored ->
        val defaults = AppPreferences()
        AppPreferences(
            themeMode = enumOrDefault(stored[THEME_MODE], defaults.themeMode),
            dynamicColor = stored[DYNAMIC_COLOR] ?: defaults.dynamicColor,
            showSystemApps = stored[SHOW_SYSTEM_APPS] ?: defaults.showSystemApps,
            proxySortOrder = enumOrDefault(stored[PROXY_SORT_ORDER], defaults.proxySortOrder),
        )
    }

    suspend fun setThemeMode(mode: ThemeMode) {
        dataStore.edit { it[THEME_MODE] = mode.name }
    }

    suspend fun setDynamicColor(enabled: Boolean) {
        dataStore.edit { it[DYNAMIC_COLOR] = enabled }
    }

    suspend fun setShowSystemApps(show: Boolean) {
        dataStore.edit { it[SHOW_SYSTEM_APPS] = show }
    }

    suspend fun setProxySortOrder(order: ProxySortOrder) {
        dataStore.edit { it[PROXY_SORT_ORDER] = order.name }
    }

    private inline fun <reified E : Enum<E>> enumOrDefault(name: String?, default: E): E =
        enumValues<E>().firstOrNull { it.name == name } ?: default

    private companion object {
        val THEME_MODE = stringPreferencesKey("theme_mode")
        val DYNAMIC_COLOR = booleanPreferencesKey("dynamic_color")
        val SHOW_SYSTEM_APPS = booleanPreferencesKey("show_system_apps")
        val PROXY_SORT_ORDER = stringPreferencesKey("proxy_sort_order")
    }
}
