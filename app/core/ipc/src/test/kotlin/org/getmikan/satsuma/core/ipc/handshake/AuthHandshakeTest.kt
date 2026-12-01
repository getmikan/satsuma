package org.getmikan.satsuma.core.ipc.handshake

import java.io.IOException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.common.shell.RootCommand
import org.getmikan.satsuma.core.common.shell.RootShellException
import org.getmikan.satsuma.core.common.shell.ShellResult
import org.getmikan.satsuma.core.ipc.fake.FakeRootShell
import org.getmikan.satsuma.core.ipc.fake.Grants
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.rpc.SatsumaJson

class AuthHandshakeTest {

    private suspend fun outcomeOf(answer: () -> ShellResult): HandshakeOutcome {
        val shell = FakeRootShell(answer)
        val outcome = AuthHandshake(shell, SatsumaJson.default, Grants.clock).run()
        assertEquals(listOf(RootCommand.AUTH_ISSUE), shell.commands)
        return outcome
    }

    private suspend fun refusal(answer: () -> ShellResult): DaemonConnectionState =
        assertIs<HandshakeOutcome.Refused>(outcomeOf(answer)).state

    private fun exit(code: Int, stderr: String = "") = ShellResult(exitCode = code, stdout = "", stderr = stderr)

    @Test
    fun exitZeroWithAGrantConnects() = runTest {
        val outcome = assertIs<HandshakeOutcome.Granted>(outcomeOf { Grants.granted(port = SatsumaContract.DEFAULT_APP_PORT) })

        assertEquals(SatsumaContract.DEFAULT_APP_PORT, outcome.grant.port)
    }

    // SAT-002: any app may bind a port from 1024 up and pose as satsumad after it died.
    @Test
    fun aGrantForAPortAnyAppCanBindIsRefused() = runTest {
        val port = SatsumaContract.PRIVILEGED_PORT_LIMIT

        val failed = assertIs<DaemonConnectionState.Failed>(refusal { Grants.granted(port) })

        assertTrue("port $port" in failed.message, failed.message)
        assertIs<HandshakeOutcome.Granted>(outcomeOf { Grants.granted(port - 1) })
    }

    @Test
    fun exitZeroWithoutAValidGrantFails() = runTest {
        assertIs<DaemonConnectionState.Failed>(refusal { ShellResult(0, "garbage", "") })
    }

    @Test
    fun daemonDownIsExitThree() = runTest {
        assertEquals(DaemonConnectionState.DaemonNotRunning, refusal { exit(3) })
    }

    @Test
    fun missingBinaryMeansTheModuleIsMissing() = runTest {
        assertEquals(DaemonConnectionState.ModuleMissing, refusal { exit(127, "sh: /data/adb/satsuma/bin/satsumad: not found") })
        assertEquals(DaemonConnectionState.ModuleMissing, refusal { exit(126) })
    }

    @Test
    fun suThatCannotStartMeansNoRoot() = runTest {
        assertEquals(DaemonConnectionState.NoRoot, refusal { throw RootShellException.Unavailable(IOException("no su")) })
    }

    @Test
    fun deniedRootMeansNoRoot() = runTest {
        assertEquals(DaemonConnectionState.NoRoot, refusal { exit(13, "Permission denied") })
        assertEquals(DaemonConnectionState.NoRoot, refusal { exit(1, "Permission denied\n") })
        assertEquals(DaemonConnectionState.NoRoot, refusal { exit(1, "su: permission denied") })
    }

    @Test
    fun otherFailuresCarryADetail() = runTest {
        val failed = assertIs<DaemonConnectionState.Failed>(refusal { exit(1, "dial unix admin.sock: connect: permission denied") })

        assertEquals("auth-issue exited with 1: dial unix admin.sock: connect: permission denied", failed.message)
        assertIs<DaemonConnectionState.Failed>(refusal { exit(4) })
        assertIs<DaemonConnectionState.Failed>(refusal { exit(2) })
    }

    @Test
    fun anUnansweredPromptFails() = runTest {
        assertIs<DaemonConnectionState.Failed>(refusal { throw RootShellException.TimedOut(60.seconds) })
    }
}
