package org.getmikan.satsuma.core.common.shell

import java.io.ByteArrayInputStream
import java.io.InputStream
import java.io.OutputStream

/** A process whose output is ready at once and which exits after [exitAfterChecks] liveness checks, or never. */
class FakeProcess(
    stdout: ByteArray = ByteArray(0),
    stderr: ByteArray = ByteArray(0),
    private val exitCode: Int = 0,
    private val exitAfterChecks: Int? = 0,
) : Process() {
    private val stdoutStream = ByteArrayInputStream(stdout)
    private val stderrStream = ByteArrayInputStream(stderr)
    private var checks = 0
    var destroyed = false
        private set

    override fun getOutputStream(): OutputStream = OutputStream.nullOutputStream()

    override fun getInputStream(): InputStream = stdoutStream

    override fun getErrorStream(): InputStream = stderrStream

    override fun waitFor(): Int = exitCode

    override fun isAlive(): Boolean {
        if (destroyed) return false
        val limit = exitAfterChecks ?: return true
        return checks++ < limit
    }

    override fun exitValue(): Int {
        check(!isAliveWithoutCounting()) { "still running" }
        return exitCode
    }

    override fun destroy() {
        destroyed = true
    }

    private fun isAliveWithoutCounting(): Boolean {
        if (destroyed) return false
        val limit = exitAfterChecks ?: return true
        return checks < limit
    }
}
