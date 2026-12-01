package org.getmikan.satsuma.feature.integration.control

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import kotlin.test.assertEquals
import kotlin.test.assertTrue
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.ProfileContent
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.InMemoryDataStore
import org.getmikan.satsuma.core.testing.SilentLogger
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ControlRequestHandlerTest {
    private val context: Context = ApplicationProvider.getApplicationContext()
    private val api = FakeDaemonApi()
    private val apiSwitch = ControlApiSwitch(context)
    private val secrets = ControlSecretStore(InMemoryDataStore(), SilentLogger)
    private val handler = ControlRequestHandler(api, apiSwitch, secrets, SilentLogger)

    private suspend fun enable(): String = secrets.ensure().also { apiSwitch.setEnabled(true) }

    private suspend fun send(command: String?, secret: String?, profileId: String? = null) =
        handler.handle(ControlRequest(command = command, profileId = profileId, secret = secret))

    private fun ok(state: DaemonState) =
        ControlDecision.Replied(ControlContract.RESULT_OK, ControlRequestHandler.DATA_OK_PREFIX + state.name.lowercase())

    @Test
    fun apiThatWasNeverEnabledIgnoresEvenTheRightSecret() = runTest {
        val secret = secrets.ensure()

        assertEquals(ControlDecision.Ignored(IgnoreReason.DISABLED), send("start", secret))
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun apiTurnedOffAgainIgnoresCommands() = runTest {
        val secret = enable()
        apiSwitch.setEnabled(false)

        assertEquals(ControlDecision.Ignored(IgnoreReason.DISABLED), send("stop", secret))
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun missingOrWrongSecretIsRefusedWithoutCallingTheDaemon() = runTest {
        val secret = enable()
        val oneCharOff = secret.dropLast(1) + if (secret.last() == 'A') 'B' else 'A'

        listOf(null, "", " ", oneCharOff, secret.lowercase().takeIf { it != secret }, secret + "x", secret.dropLast(1))
            .forEach { candidate -> assertEquals(ControlDecision.Ignored(IgnoreReason.UNAUTHORIZED), send("stop", candidate)) }
        assertTrue(api.calls.isEmpty())
    }

    // Counting failures would let any app on the phone lock the user's automations out.
    @Test
    fun aFloodOfWrongSecretsNeverLocksOutTheRightOne() = runTest {
        val secret = enable()
        repeat(WRONG_GUESSES) { send("stop", "guess-$it") }

        assertEquals(ok(DaemonState.RUNNING), send("start", secret))
        assertEquals(listOf("start"), api.calls)
    }

    @Test
    fun withoutAStoredSecretNothingIsAccepted() = runTest {
        apiSwitch.setEnabled(true)

        assertEquals(ControlDecision.Ignored(IgnoreReason.UNAUTHORIZED), send("start", ""))
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun unreadableRequestIsIgnored() = runTest {
        enable()

        assertEquals(ControlDecision.Ignored(IgnoreReason.MALFORMED), handler.handle(null))
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun unknownCommandIsRejectedAfterAuthentication() = runTest {
        val secret = enable()

        listOf(null, "", "Start", "START", " start", "shutdown", "start;stop").forEach { command ->
            assertEquals(
                ControlDecision.Replied(ControlContract.RESULT_BAD_REQUEST, ControlContract.DATA_BAD_COMMAND),
                send(command, secret),
            )
        }
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun activateProfileWithABadIdIsRejected() = runTest {
        val secret = enable()

        listOf(null, "", "Home", "../../state", "home id", "home;reboot", "a".repeat(65)).forEach { id ->
            assertEquals(
                ControlDecision.Replied(ControlContract.RESULT_BAD_REQUEST, ControlContract.DATA_BAD_PROFILE_ID),
                send("activate_profile", secret, profileId = id),
            )
        }
        assertTrue(api.calls.isEmpty())
    }

    @Test
    fun rightSecretRunsTheCommandOnTheDaemon() = runTest {
        val secret = enable()
        api.profiles["work-2"] = ProfileContent(ProfileInfo(id = "work-2", name = "Work"), "")

        assertEquals(ok(DaemonState.RUNNING), send("start", secret))
        assertEquals(ok(DaemonState.RUNNING), send("restart", secret))
        assertEquals(ok(DaemonState.STOPPED), send("stop", secret))
        assertEquals(ok(DaemonState.STOPPED), send("activate_profile", secret, profileId = "work-2"))
        assertEquals(listOf("start", "restart", "stop", "activateProfile"), api.calls)
        assertEquals("work-2", api.status.activeProfile?.id)
    }

    @Test
    fun toggleStopsAnEngagedProxyAndStartsAStoppedOne() = runTest {
        val secret = enable()
        val expected = mapOf(
            DaemonState.RUNNING to "stop",
            DaemonState.PAUSED to "stop",
            DaemonState.FAILSAFE to "stop",
            DaemonState.STARTING to "stop",
            DaemonState.STOPPED to "start",
            DaemonState.STOPPING to "start",
        )

        expected.forEach { (state, call) ->
            api.status = DaemonStatus(state = state)
            api.calls.clear()
            send("toggle", secret)
            assertEquals(listOf("status", call), api.calls, "toggle from $state")
        }
    }

    @Test
    fun daemonFailuresAreReportedToAuthenticatedCallers() = runTest {
        val secret = enable()
        val cases = mapOf(
            SatsumaException.Rpc(RpcErrorCodes.BUSY, "busy", null) to
                ControlDecision.Replied(ControlContract.RESULT_DAEMON_ERROR, "rpc:${RpcErrorCodes.BUSY}"),
            SatsumaException.Transport("reset") to
                ControlDecision.Replied(ControlContract.RESULT_DAEMON_ERROR, ControlRequestHandler.DATA_TRANSPORT),
            SatsumaException.Unavailable(DaemonConnectionState.NoRoot) to
                ControlDecision.Replied(ControlContract.RESULT_UNAVAILABLE, ControlRequestHandler.DATA_UNAVAILABLE),
        )

        cases.forEach { (failure, reply) ->
            api.failures["start"] = failure
            assertEquals(reply, send("start", secret))
        }
    }

    @Test
    fun aDaemonThatDoesNotAnswerTimesOut() = runTest {
        val secret = enable()
        api.gate = CompletableDeferred()

        assertEquals(
            ControlDecision.Replied(ControlContract.RESULT_TIMEOUT, ControlRequestHandler.DATA_TIMEOUT),
            send("start", secret),
        )
    }

    private companion object {
        const val WRONG_GUESSES = 50
    }
}
