package org.getmikan.satsuma.feature.integration.control

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Looper
import androidx.test.core.app.ApplicationProvider
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.ApplicationScope
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.junit.Test
import org.junit.runner.RunWith
import org.koin.core.context.startKoin
import org.koin.core.context.stopKoin
import org.koin.dsl.module
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

/** End to end: an ordered broadcast to the manifest receiver, as adb am broadcast sends it. */
@RunWith(RobolectricTestRunner::class)
class ControlReceiverTest {
    private val context: Context = ApplicationProvider.getApplicationContext()
    private val api = FakeDaemonApi()
    private val secrets = ControlSecretStore(InMemoryDataStore(), SilentLogger)
    private val apiSwitch = ControlApiSwitch(context)
    private lateinit var secret: String

    @BeforeTest
    fun setUp() {
        startKoin {
            modules(
                module {
                    single<SatsumaDaemonApi> { api }
                    single<Logger> { SilentLogger }
                    single { secrets }
                    single { apiSwitch }
                    single { ControlRequestHandler(get(), get(), get(), get()) }
                    single(ApplicationScope) { CoroutineScope(Dispatchers.Unconfined) }
                },
            )
        }
        secret = runBlocking { secrets.ensure() }
    }

    @AfterTest
    fun tearDown() {
        stopKoin()
    }

    private fun send(intent: Intent): ResultCapture {
        val result = ResultCapture()
        context.sendOrderedBroadcast(intent, null, result, null, ControlContract.RESULT_NONE, null, null)
        shadowOf(Looper.getMainLooper()).idle()
        assertTrue(result.delivered, "the ordered broadcast must complete")
        return result
    }

    private fun command(command: String, secret: String?, profileId: String? = null): Intent =
        Intent(ControlContract.ACTION).setPackage(context.packageName).apply {
            putExtra(ControlContract.EXTRA_COMMAND, command)
            secret?.let { putExtra(ControlContract.EXTRA_SECRET, it) }
            profileId?.let { putExtra(ControlContract.EXTRA_PROFILE_ID, it) }
        }

    private fun assertIgnored(result: ResultCapture) {
        assertEquals(ControlContract.RESULT_NONE, result.code)
        assertNull(result.data)
        assertTrue(api.calls.isEmpty(), "the daemon must not be called, got ${api.calls}")
    }

    @Test
    fun apiOffByDefaultIgnoresCommands() {
        assertIgnored(send(command("start", secret)))
    }

    @Test
    fun missingOrWrongSecretGetsNoAnswer() {
        apiSwitch.setEnabled(true)

        assertIgnored(send(command("stop", secret = null)))
        assertIgnored(send(command("stop", secret = "not-the-secret")))
    }

    @Test
    fun secretOfAnotherTypeCountsAsMissing() {
        apiSwitch.setEnabled(true)
        val intent = command("stop", secret = null).putExtra(ControlContract.EXTRA_SECRET, secret.toByteArray())

        assertIgnored(send(intent))
    }

    @Test
    fun rightSecretStartsTheProxyAndReportsTheNewState() {
        apiSwitch.setEnabled(true)

        val result = send(command("start", secret))

        assertEquals(ControlContract.RESULT_OK, result.code)
        assertEquals("ok:running", result.data)
        assertEquals(listOf("start"), api.calls)
    }

    @Test
    fun aFloodOfWrongSecretsNeverLocksOutTheRightOne() {
        apiSwitch.setEnabled(true)
        repeat(WRONG_GUESSES) { send(command("stop", "guess-$it")) }

        val result = send(command("start", secret))

        assertEquals(ControlContract.RESULT_OK, result.code)
        assertEquals(listOf("start"), api.calls)
    }

    @Test
    fun unknownCommandIsReportedAsABadRequest() {
        apiSwitch.setEnabled(true)

        val result = send(command("reboot", secret))

        assertEquals(ControlContract.RESULT_BAD_REQUEST, result.code)
        assertEquals(ControlContract.DATA_BAD_COMMAND, result.data)
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun activateProfileWithABadIdIsReportedAsABadRequest() {
        apiSwitch.setEnabled(true)

        val result = send(command("activate_profile", secret, profileId = "../profiles"))

        assertEquals(ControlContract.RESULT_BAD_REQUEST, result.code)
        assertEquals(ControlContract.DATA_BAD_PROFILE_ID, result.data)
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun otherActionsAreNotHandled() {
        apiSwitch.setEnabled(true)
        val intent = command("start", secret).setAction("org.getmikan.satsuma.action.OTHER")
            .setClassName(context, ControlReceiver::class.java.name)

        assertIgnored(send(intent))
    }

    private class ResultCapture : BroadcastReceiver() {
        var delivered = false
        var code: Int? = null
        var data: String? = null

        override fun onReceive(context: Context, intent: Intent) {
            delivered = true
            code = resultCode
            data = resultData
        }
    }

    private companion object {
        const val WRONG_GUESSES = 20
    }
}
