package org.getmikan.satsuma.core.common.shell

import java.io.IOException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.model.SatsumaContract

@OptIn(ExperimentalCoroutinesApi::class)
class SuRootShellTest {
    private val dispatcher = StandardTestDispatcher()
    private val dispatchers = AppDispatchers(io = dispatcher, default = dispatcher)

    private fun runShellTest(block: suspend TestScope.() -> Unit) = runTest(dispatcher) { block() }

    @Test
    fun runsTheContractCommandAndCollectsItsOutput() = runShellTest {
        val launched = mutableListOf<String>()
        val process = FakeProcess(stdout = "grant\n".toByteArray(), stderr = "note".toByteArray(), exitCode = 3, exitAfterChecks = 2)
        val shell = SuRootShell(dispatchers) { line -> process.also { launched += line } }

        val result = shell.run(RootCommand.AUTH_ISSUE, 60.seconds)

        assertEquals(listOf(SatsumaContract.AUTH_ISSUE_COMMAND), launched)
        assertEquals(3, result.exitCode)
        assertEquals("grant\n", result.stdout)
        assertEquals("note", result.stderr)
    }

    @Test
    fun outputBeyondTheCapIsDiscarded() = runShellTest {
        val huge = ByteArray(200 * 1024) { 'a'.code.toByte() }
        val shell = SuRootShell(dispatchers) { FakeProcess(stdout = huge) }

        val result = shell.run(RootCommand.AUTH_ISSUE, 60.seconds)

        assertEquals(64 * 1024, result.stdout.length)
    }

    @Test
    fun aCommandThatNeverEndsTimesOutAndIsKilled() = runShellTest {
        val process = FakeProcess(exitAfterChecks = null)
        val shell = SuRootShell(dispatchers) { process }

        assertFailsWith<RootShellException.TimedOut> { shell.run(RootCommand.AUTH_ISSUE, 60.seconds) }

        assertTrue(process.destroyed)
        assertEquals(60_000L, currentTime)
    }

    @Test
    fun missingSuIsReportedAsUnavailable() = runShellTest {
        val shell = SuRootShell(dispatchers) { throw IOException("Cannot run program \"su\"") }

        assertFailsWith<RootShellException.Unavailable> { shell.run(RootCommand.AUTH_ISSUE, 60.seconds) }
    }

    @Test
    fun resultHidesStdoutFromLogs() {
        val result = ShellResult(exitCode = 0, stdout = "secret-token", stderr = "")

        assertEquals("ShellResult(exitCode=0)", result.toString())
    }
}
