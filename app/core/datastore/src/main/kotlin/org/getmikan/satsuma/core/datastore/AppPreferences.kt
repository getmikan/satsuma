package org.getmikan.satsuma.core.datastore

/** Settings of the app itself (not of the daemon). The language lives in AppCompat, see [AppLanguageSwitcher]. */
data class AppPreferences(
    val themeMode: ThemeMode = ThemeMode.SYSTEM,
    /** Monet colors from the wallpaper; the mandarin scheme otherwise. */
    val dynamicColor: Boolean = true,
    val showSystemApps: Boolean = false,
    val proxySortOrder: ProxySortOrder = ProxySortOrder.PROFILE,
)
