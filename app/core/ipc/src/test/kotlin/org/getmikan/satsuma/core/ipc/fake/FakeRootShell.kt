package org.getmikan.satsuma.core.ipc.fake

import kotlin.time.Duration
import org.getmikan.satsuma.core.common.shell.RootCommand
import org.getmikan.satsuma.core.common.shell.RootShell
import org.getmikan.satsuma.core.common.shell.ShellResult

/** Answers every su call with [answer]; counts calls so tests can tell when a handshake ran. */
class FakeRootShell(var answer: () -> ShellResult) : RootShell {
    var runs = 0
        private set
    val commands = mutableListOf<RootCommand>()

    override suspend fun run(command: RootCommand, timeout: Duration): ShellResult {
        runs++
        commands += command
        return answer()
    }
}
