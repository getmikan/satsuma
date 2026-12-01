package org.getmikan.satsuma.core.ui.component

import android.view.Window
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.compose.material3.Text
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.window.Dialog
import kotlin.test.Test
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertTrue
import org.junit.Rule
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowDialog

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class SecureWindowTest {
    @get:Rule
    val compose = createAndroidComposeRule<ComponentActivity>()

    private fun Window.isSecure(): Boolean = attributes.flags and WindowManager.LayoutParams.FLAG_SECURE != 0

    @Test
    fun theFlagIsSetOnlyWhileActive() {
        var active by mutableStateOf(true)
        compose.setContent { SecureWindowWhile(active) }
        compose.waitForIdle()
        assertTrue(compose.activity.window.isSecure())

        active = false
        compose.waitForIdle()

        assertFalse(compose.activity.window.isSecure())
    }

    @Test
    fun aDialogShownMeanwhileTakesTheFlagToo() {
        compose.setContent {
            SecureWindowWhile(true)
            Dialog(onDismissRequest = {}) { Text("subscription link") }
        }
        compose.waitForIdle()

        val dialog = assertNotNull(ShadowDialog.getLatestDialog())
        assertTrue(assertNotNull(dialog.window).isSecure())
    }
}
