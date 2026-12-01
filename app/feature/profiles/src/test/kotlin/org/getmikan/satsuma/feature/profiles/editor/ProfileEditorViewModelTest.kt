package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.ui.text.input.TextFieldValue
import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ValidationResult
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.ui.notice.Notice
import org.getmikan.satsuma.feature.profiles.ProfilesTestEnvironment
import org.getmikan.satsuma.feature.profiles.R
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class ProfileEditorViewModelTest {
    private val api = FakeDaemonApi()
    private lateinit var environment: ProfilesTestEnvironment

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        api.profiles["home"] = ProfileContent(ProfileInfo(id = "home", name = "Home"), "proxies: []\n")
    }

    @AfterTest
    fun tearDown() {
        environment.database.close()
        Dispatchers.resetMain()
    }

    private fun TestScope.editor(profileId: String): ProfileEditorViewModel {
        environment = ProfilesTestEnvironment(api, backgroundScope)
        return ProfileEditorViewModel(profileId, environment.repository)
    }

    private suspend fun ReceiveTurbine<ProfileEditorUiState>.awaitUntil(predicate: (ProfileEditorUiState) -> Boolean): ProfileEditorUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun theContentLoadsAndEditsMakeItDirty() = runTest {
        val editor = editor("home")

        editor.state.test(timeout = FLOW_TIMEOUT) {
            assertEquals("Home", awaitUntil { it.loaded }.name)
            assertEquals("proxies: []\n", editor.text.value.text)
            editor.onTextChange(TextFieldValue("proxies: [a]\n"))
            assertTrue(awaitUntil { it.dirty }.dirty)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aRefusedProfileIsNotSaved() = runTest {
        api.validation = ValidationResult(ok = false, output = "line 1: proxies: unknown proxy type", durationMs = 40)
        val editor = editor("home")

        editor.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.loaded }
            editor.onTextChange(TextFieldValue("proxies: [broken]\n"))
            editor.save()
            val refused = awaitUntil { it.check != null && !it.saving }
            val check = assertNotNull(refused.check)
            assertFalse(check.ok)
            assertEquals("line 1: proxies: unknown proxy type", check.output)
            assertTrue(refused.dirty)
            cancelAndIgnoreRemainingEvents()
        }
        assertFalse("putProfile" in api.calls)
        assertEquals("proxies: []\n", api.profiles.getValue("home").content)
    }

    @Test
    fun anAcceptedProfileIsSavedAfterTheCheck() = runTest {
        val editor = editor("home")

        editor.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.loaded }
            editor.onTextChange(TextFieldValue("proxies: []\nrules: []\n"))
            editor.save()
            val saved = awaitUntil { it.notice != null }
            assertEquals(Notice.Done(R.string.editor_saved), saved.notice)
            assertFalse(saved.dirty)
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(listOf("validateProfile", "putProfile"), api.calls.filter { it == "validateProfile" || it == "putProfile" })
        assertEquals("proxies: []\nrules: []\n", api.profiles.getValue("home").content)
    }

    @Test
    fun aNewProfileIsCreatedOnceAndThenReplaced() = runTest {
        val editor = editor("")

        editor.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.loaded }
            editor.onNameChange("Mine")
            editor.onTextChange(TextFieldValue("proxies: []\n"))
            editor.save()
            awaitUntil { it.notice != null }
            editor.onNoticeShown()
            editor.onTextChange(TextFieldValue("proxies: []\nmode: rule\n"))
            editor.save()
            awaitUntil { it.notice != null }
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(listOf("Home", "Mine"), api.profiles.values.map { it.info.name })
        assertEquals("proxies: []\nmode: rule\n", api.profiles.values.last().content)
    }

    @Test
    fun aBlankNameCannotBeSaved() = runTest {
        val editor = editor("")

        editor.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.loaded }
            editor.onTextChange(TextFieldValue("proxies: []\n"))
            editor.save()
            cancelAndIgnoreRemainingEvents()
        }
        assertFalse("validateProfile" in api.calls)
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
