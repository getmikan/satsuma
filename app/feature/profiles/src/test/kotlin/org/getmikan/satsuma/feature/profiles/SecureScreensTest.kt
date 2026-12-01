package org.getmikan.satsuma.feature.profiles

import android.view.Window
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import kotlin.test.AfterTest
import kotlin.test.Test
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertTrue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorScreen
import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorViewModel
import org.junit.Rule
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowDialog

/** SAT-014: profiles hold server passwords and subscription links hold panel tokens. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class SecureScreensTest {
    @get:Rule
    val compose = createAndroidComposeRule<ComponentActivity>()

    private val api = FakeDaemonApi()
    private val scope = CoroutineScope(SupervisorJob())
    private val environment = ProfilesTestEnvironment(api, scope)

    @AfterTest
    fun tearDown() {
        environment.database.close()
        scope.cancel()
    }

    private fun Window.isSecure(): Boolean = attributes.flags and WindowManager.LayoutParams.FLAG_SECURE != 0

    @Test
    fun theEditorIsKeptOutOfScreenshotsWhileShown() {
        api.profiles["home"] = ProfileContent(ProfileInfo(id = "home", name = "Home"), "proxies: [{name: nl, password: hunter2}]\n")
        val viewModel = ProfileEditorViewModel("home", environment.repository)
        var shown by mutableStateOf(true)
        compose.setContent { if (shown) ProfileEditorScreen("home", onBack = {}, viewModel = viewModel) }
        compose.waitForIdle()
        assertTrue(compose.activity.window.isSecure())

        shown = false
        compose.waitForIdle()

        assertFalse(compose.activity.window.isSecure())
    }

    @Test
    fun theSubscriptionDialogIsKeptOutOfScreenshots() {
        compose.setContent { AddSubscriptionDialog(isValidUrl = { true }, onAdd = { _, _, _ -> }, onDismiss = {}) }
        compose.waitForIdle()

        assertTrue(compose.activity.window.isSecure())
        assertTrue(assertNotNull(assertNotNull(ShadowDialog.getLatestDialog()).window).isSecure())
    }
}
