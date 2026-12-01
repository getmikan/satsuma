package org.getmikan.satsuma.feature.integration.control

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStoreFile
import java.io.IOException
import java.security.SecureRandom
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import org.getmikan.satsuma.core.common.log.Logger

/**
 * Keeps the Intent API secret in the module's own DataStore file inside the app's private storage.
 * Disabling the API keeps the secret, so automations work again after re-enabling; only
 * [regenerate] invalidates them.
 */
class ControlSecretStore(
    private val dataStore: DataStore<Preferences>,
    private val logger: Logger,
    private val random: SecureRandom = SecureRandom(),
) {
    /** The stored secret, or null; an unreadable file reads as no secret, so every request is refused. */
    val secret: Flow<String?> = dataStore.data
        .catch { e ->
            if (e !is IOException) throw e
            logger.warn(TAG, "secret store unreadable (${e.javaClass.simpleName})")
            emit(emptyPreferences())
        }
        .map { it[SECRET_KEY] }

    suspend fun current(): String? = secret.first()

    /** Returns the stored secret, generating one the first time the API is enabled. */
    suspend fun ensure(): String {
        val updated = dataStore.edit { prefs ->
            if (prefs[SECRET_KEY].isNullOrEmpty()) prefs[SECRET_KEY] = ControlSecret.generate(random)
        }
        return checkNotNull(updated[SECRET_KEY])
    }

    suspend fun regenerate(): String {
        val fresh = ControlSecret.generate(random)
        dataStore.edit { it[SECRET_KEY] = fresh }
        return fresh
    }

    companion object {
        private const val TAG = "Integration"
        private const val FILE_NAME = "satsuma_integration"
        private val SECRET_KEY = stringPreferencesKey("intent_api_secret")

        /** One instance per process: DataStore refuses two live stores on the same file. */
        fun create(context: Context, logger: Logger): ControlSecretStore = ControlSecretStore(
            PreferenceDataStoreFactory.create(
                corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
                produceFile = { context.preferencesDataStoreFile(FILE_NAME) },
            ),
            logger,
        )
    }
}
