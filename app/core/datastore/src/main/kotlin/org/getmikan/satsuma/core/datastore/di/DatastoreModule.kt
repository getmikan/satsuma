package org.getmikan.satsuma.core.datastore.di

import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.preferencesDataStoreFile
import org.getmikan.satsuma.core.datastore.AppLanguageSwitcher
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.koin.android.ext.koin.androidContext
import org.koin.dsl.module

private const val PREFERENCES_FILE = "app_preferences"

val datastoreModule = module {
    single {
        AppPreferencesStore(
            PreferenceDataStoreFactory.create { androidContext().preferencesDataStoreFile(PREFERENCES_FILE) },
        )
    }
    single { AppLanguageSwitcher() }
}
