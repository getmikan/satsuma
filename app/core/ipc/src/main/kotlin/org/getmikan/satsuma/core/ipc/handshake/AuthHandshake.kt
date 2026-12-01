package org.getmikan.satsuma.core.ipc.handshake

import java.time.Clock
import kotlin.time.Duration.Companion.seconds
import kotlinx.serialization.json.Json
import org.getmikan.satsuma.core.common.shell.RootCommand
import org.getmikan.satsuma.core.common.shell.RootShell
import org.getmikan.satsuma.core.common.shell.RootShellException
import org.getmikan.satsuma.core.common.shell.ShellResult
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.api.DaemonConnectionState

/** Runs `su -c satsumad auth-issue` and turns its exit code and output into a grant or a reason. */
internal class AuthHandshake(
    private val shell: RootShell,
    private val json: Json,
    private val clock: Clock,
) {
    suspend fun run(): HandshakeOutcome {
        val result = try {
            shell.run(RootCommand.AUTH_ISSUE, SU_TIMEOUT)
        } catch (e: RootShellException.Unavailable) {
            return HandshakeOutcome.Refused(DaemonConnectionState.NoRoot)
        } catch (e: RootShellException.TimedOut) {
            return HandshakeOutcome.Refused(DaemonConnectionState.Failed(TIMED_OUT))
        }
        return outcomeOf(result)
    }

    private fun outcomeOf(result: ShellResult): HandshakeOutcome = when (result.exitCode) {
        SatsumaContract.AUTH_EXIT_OK -> grantOf(result)
        SatsumaContract.AUTH_EXIT_DAEMON_DOWN -> HandshakeOutcome.Refused(DaemonConnectionState.DaemonNotRunning)
        SHELL_CANNOT_EXECUTE, SHELL_NOT_FOUND -> HandshakeOutcome.Refused(DaemonConnectionState.ModuleMissing)
        SU_DENIED -> HandshakeOutcome.Refused(DaemonConnectionState.NoRoot)
        else -> HandshakeOutcome.Refused(failureOf(result))
    }

    private fun grantOf(result: ShellResult): HandshakeOutcome {
        val grant = AuthGrantParser.parse(json, result.stdout, clock.instant())
            ?: return HandshakeOutcome.Refused(DaemonConnectionState.Failed(INVALID_GRANT))
        // Only root can listen below the limit. Above it, any app could hold the port after satsumad
        // died and receive profiles, the age key and settings.
        if (grant.port >= SatsumaContract.PRIVILEGED_PORT_LIMIT) {
            return HandshakeOutcome.Refused(DaemonConnectionState.Failed(unprivilegedPort(grant.port)))
        }
        return HandshakeOutcome.Granted(grant)
    }

    private fun unprivilegedPort(port: Int): String =
        "auth-issue offered port $port; the app talks to satsumad only below ${SatsumaContract.PRIVILEGED_PORT_LIMIT}, " +
            "where no other app can listen"

    private fun failureOf(result: ShellResult): DaemonConnectionState {
        if (isSuDenial(result.stderr)) return DaemonConnectionState.NoRoot
        val message = when (result.exitCode) {
            SatsumaContract.AUTH_EXIT_NOT_INSTALLED -> NOT_INSTALLED
            SatsumaContract.AUTH_EXIT_USAGE -> USAGE
            else -> "auth-issue exited with ${result.exitCode}: ${firstLine(result.stderr)}"
        }
        return DaemonConnectionState.Failed(message)
    }

    // Root managers that exit with 1 instead of EACCES still print su's own denial line.
    private fun isSuDenial(stderr: String): Boolean = stderr.lineSequence()
        .map { it.trim().lowercase() }
        .any { it == DENIAL || (it.startsWith(SU_PREFIX) && it.endsWith(DENIAL)) }

    private fun firstLine(stderr: String): String =
        stderr.lineSequence().map(String::trim).firstOrNull(String::isNotEmpty)?.take(MAX_DETAIL_LENGTH).orEmpty()

    private companion object {
        /** The first su call may wait for the root prompt. */
        val SU_TIMEOUT = 60.seconds

        /** sh: the file exists but cannot be executed / does not exist. */
        const val SHELL_CANNOT_EXECUTE = 126
        const val SHELL_NOT_FOUND = 127

        /** EACCES: Magisk su after the user or a policy denied the request. */
        const val SU_DENIED = 13

        const val DENIAL = "permission denied"
        const val SU_PREFIX = "su:"
        const val MAX_DETAIL_LENGTH = 200

        const val TIMED_OUT = "the root request was not answered in time"
        const val INVALID_GRANT = "auth-issue printed no valid grant"
        const val NOT_INSTALLED = "satsumad does not find this app among the installed packages"
        const val USAGE = "satsumad rejected the auth-issue call; the module and the app versions may differ"
    }
}
