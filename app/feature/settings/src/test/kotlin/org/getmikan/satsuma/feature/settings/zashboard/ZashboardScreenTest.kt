package org.getmikan.satsuma.feature.settings.zashboard

import android.view.View
import android.view.ViewGroup
import android.webkit.WebView
import androidx.activity.ComponentActivity
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.performClick
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.SatsumaContract
import org.junit.Rule
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

/**
 * SAT-003 and SAT-021: the page keeps the controller secret in localStorage, which only
 * WebStorage.deleteAllData clears; no secret may wait there for the next page.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36], shadows = [RecordingWebStorage::class])
class ZashboardScreenTest {
    @get:Rule
    val compose = createAndroidComposeRule<ComponentActivity>()

    private val target = assertNotNull(ZashboardTarget.from(CREDENTIALS))

    @BeforeTest
    fun setUp() {
        RecordingWebStorage.reset()
    }

    private fun webView(): WebView? = compose.activity.window.decorView.findWebView()

    private fun View.findWebView(): WebView? = when (this) {
        is WebView -> this
        is ViewGroup -> (0 until childCount).firstNotNullOfOrNull { getChildAt(it).findWebView() }
        else -> null
    }

    @Test
    fun localStorageIsClearedBeforeThePageLoads() {
        val loadedWhenCleared = mutableListOf<String?>()
        RecordingWebStorage.onDeleteAllData = { loadedWhenCleared += webView()?.let { shadowOf(it).lastLoadedUrl } }

        compose.setContent { ZashboardContent(LoadState.Ready(target), onBack = {}, onRetry = {}) }
        compose.waitForIdle()

        assertEquals(listOf<String?>(null), loadedWhenCleared, "cleared once, before any page")
        assertEquals(listOf(RecordingWebStorage.DELETE_ALL_DATA), RecordingWebStorage.calls, "deleteOrigin leaves localStorage")
        assertEquals(target.uiUrl, shadowOf(assertNotNull(webView())).lastLoadedUrl)
    }

    @Test
    fun localStorageIsClearedWhenTheScreenGoesAway() {
        var shown by mutableStateOf(true)
        compose.setContent {
            if (shown) ZashboardContent(LoadState.Ready(target), onBack = {}, onRetry = {})
        }
        compose.waitForIdle()

        shown = false
        compose.waitForIdle()

        assertEquals(List(2) { RecordingWebStorage.DELETE_ALL_DATA }, RecordingWebStorage.calls)
        assertNull(webView())
    }

    @Test
    fun leavingBlanksTheStoredPasswordFirst() {
        var left = false
        compose.setContent { ZashboardContent(LoadState.Ready(target), onBack = { left = true }, onRetry = {}) }
        compose.waitForIdle()
        val page = shadowOf(assertNotNull(webView()))

        compose.onNodeWithContentDescription("Back").performClick()

        assertEquals(ZashboardScripts.forget(target), page.lastEvaluatedJavascript)
        assertFalse(left, "the screen waits for the script")
        page.lastEvaluatedJavascriptCallback.onReceiveValue("\"${ZashboardScripts.READY}\"")
        assertTrue(left)
    }

    private companion object {
        const val CONTROLLER = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}"
        val CREDENTIALS = CitrusCredentials(controllerUrl = CONTROLLER, secret = "secret-not-real", uiUrl = "$CONTROLLER/ui/")
    }
}
