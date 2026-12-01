package org.getmikan.satsuma.core.common.shell

import java.io.IOException
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers

/**
 * [RootShell] over `su -c`. The process is polled instead of blocking on its pipes: root managers
 * hand su's descriptors to the root child, so a blocked read can outlive a killed su and would
 * hang the caller. Polling keeps the wait cancellable and the timeout exact.
 */
class SuRootShell(
    private val dispatchers: AppDispatchers,
    private val launcher: SuProcessLauncher = SuProcessLauncher.System,
) : RootShell {

    override suspend fun run(command: RootCommand, timeout: Duration): ShellResult = withContext(dispatchers.io) {
        val process = try {
            launcher.launch(command.line)
        } catch (e: IOException) {
            throw RootShellException.Unavailable(e)
        }
        try {
            withTimeoutOrNull(timeout) { process.awaitResult() } ?: throw RootShellException.TimedOut(timeout)
        } catch (e: IOException) {
            throw RootShellException.Unavailable(e)
        } finally {
            process.destroyForcibly()
        }
    }

    private suspend fun Process.awaitResult(): ShellResult {
        val stdout = CappedOutput(inputStream, MAX_OUTPUT_BYTES)
        val stderr = CappedOutput(errorStream, MAX_OUTPUT_BYTES)
        while (isAlive) {
            stdout.drain()
            stderr.drain()
            delay(POLL_INTERVAL)
        }
        stdout.drain()
        stderr.drain()
        return ShellResult(exitValue(), stdout.text(), stderr.text())
    }

    private companion object {
        const val MAX_OUTPUT_BYTES = 64 * 1024
        val POLL_INTERVAL = 20.milliseconds
    }
}
