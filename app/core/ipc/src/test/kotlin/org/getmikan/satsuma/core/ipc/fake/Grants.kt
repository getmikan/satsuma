package org.getmikan.satsuma.core.ipc.fake

import java.io.File
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset
import org.getmikan.satsuma.core.common.shell.ShellResult

/** Shared test data: a fixed clock, grant lines as auth-issue prints them, contract fixtures. */
object Grants {
    val NOW: Instant = Instant.parse("2026-12-01T10:00:00Z")
    val clock: Clock = Clock.fixed(NOW, ZoneOffset.UTC)

    private const val TOKEN_LENGTH = 43
    val TOKEN_A = "token-a-".padEnd(TOKEN_LENGTH, 'a')
    val TOKEN_B = "token-b-".padEnd(TOKEN_LENGTH, 'b')

    fun line(port: Int, token: String = TOKEN_A, appId: Int = 10_321, expiresAt: Instant = NOW.plusSeconds(86_400)): String =
        """{"port":$port,"token":"$token","app_id":$appId,"expires_at":"$expiresAt"}"""

    fun granted(port: Int, token: String = TOKEN_A): ShellResult = ShellResult(exitCode = 0, stdout = line(port, token) + "\n", stderr = "")

    /** Contract fixtures shared with the daemon; Gradle runs tests from the module directory. */
    fun fixture(name: String): String = File("../../../proto/satsuma/v1/fixtures/$name").readText()
}
