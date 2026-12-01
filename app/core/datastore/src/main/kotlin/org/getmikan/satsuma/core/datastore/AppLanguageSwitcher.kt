package org.getmikan.satsuma.core.datastore

import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat

/**
 * Per-app language through AppCompat: LocaleManager on Android 13+, AppCompat's own storage
 * (autoStoreLocales) before. The system keeps the choice, so no copy lives in the DataStore.
 */
class AppLanguageSwitcher {
    fun current(): AppLanguage = AppLanguage.fromTags(AppCompatDelegate.getApplicationLocales().toLanguageTags())

    fun apply(language: AppLanguage) {
        val locales = language.tag?.let(LocaleListCompat::forLanguageTags) ?: LocaleListCompat.getEmptyLocaleList()
        AppCompatDelegate.setApplicationLocales(locales)
    }
}
