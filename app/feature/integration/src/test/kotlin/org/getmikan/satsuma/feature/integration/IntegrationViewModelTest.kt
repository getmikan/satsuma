package org.getmikan.satsuma.feature.integration

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotEquals
import kotlin.test.assertNotNull
import kotlin.test.assertTrue
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.ui.notice.Notice
import org.getmikan.satsuma.feature.integration.control.ControlApiSwitch
import org.getmikan.satsuma.feature.integration.control.ControlSecretStore
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class IntegrationViewModelTest {
    private val context: Context = ApplicationProvider.getApplicationContext()
    private val apiSwitch = ControlApiSwitch(context)
    private val secrets = ControlSecretStore(InMemoryDataStore(), SilentLogger)

    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @AfterTest
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun viewModel() = IntegrationViewModel(apiSwitch, secrets, SilentLogger)

    @Test
    fun startsOffWithoutASecret() {
        val state = viewModel().state.value

        assertFalse(state.intentApiEnabled)
        assertEquals(null, state.secret)
    }

    @Test
    fun enablingCreatesTheSecretAndEnablesTheReceiver() {
        val model = viewModel()

        model.setIntentApiEnabled(true)

        assertTrue(apiSwitch.isEnabled())
        assertTrue(model.state.value.intentApiEnabled)
        assertEquals(runBlocking { secrets.current() }, assertNotNull(model.state.value.secret))
    }

    @Test
    fun disablingKeepsTheSecretButHidesIt() {
        val model = viewModel()
        model.setIntentApiEnabled(true)
        val secret = model.state.value.secret
        model.setSecretVisible(true)

        model.setIntentApiEnabled(false)

        assertFalse(apiSwitch.isEnabled())
        assertEquals(secret, model.state.value.secret)
        assertFalse(model.state.value.secretVisible)
    }

    @Test
    fun regeneratingReplacesTheSecretAndSaysSo() {
        val model = viewModel()
        model.setIntentApiEnabled(true)
        val old = model.state.value.secret

        model.regenerateSecret()

        assertNotEquals(old, model.state.value.secret)
        assertEquals(Notice.Done(R.string.integration_message_secret_regenerated), model.state.value.notice)
    }

    @Test
    fun stateTextNeverContainsTheSecret() {
        val model = viewModel()
        model.setIntentApiEnabled(true)
        model.setSecretVisible(true)

        val state = model.state.value

        assertFalse(state.toString().contains(assertNotNull(state.secret)))
    }
}
