package org.getmikan.satsuma

import android.graphics.Color
import android.os.Bundle
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.appcompat.app.AppCompatActivity
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.datastore.AppPreferences
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.ui.navigation.AppNavigation
import org.getmikan.satsuma.ui.theme.SatsumaTheme
import org.getmikan.satsuma.ui.theme.isDarkTheme
import org.koin.android.ext.android.inject

/** AppCompat so per-app languages apply on Android 12 too (AppCompatDelegate.setApplicationLocales). */
class MainActivity : AppCompatActivity() {
    private val preferencesStore: AppPreferencesStore by inject()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            val preferences by preferencesStore.preferences.collectAsStateWithLifecycle(initialValue = AppPreferences())
            val dark = isDarkTheme(preferences.themeMode)
            // The system bars follow the app theme, which may differ from the system one.
            DisposableEffect(dark) {
                enableEdgeToEdge(
                    statusBarStyle = SystemBarStyle.auto(Color.TRANSPARENT, Color.TRANSPARENT) { dark },
                    navigationBarStyle = SystemBarStyle.auto(LIGHT_SCRIM, DARK_SCRIM) { dark },
                )
                onDispose {}
            }
            SatsumaTheme(dark = dark, dynamicColor = preferences.dynamicColor) {
                AppNavigation(appVersion = BuildConfig.VERSION_NAME)
            }
        }
    }

    private companion object {
        /** The scrims androidx.activity uses for three-button navigation. */
        val LIGHT_SCRIM = Color.argb(0xe6, 0xFF, 0xFF, 0xFF)
        val DARK_SCRIM = Color.argb(0x80, 0x1b, 0x1b, 0x1b)
    }
}
