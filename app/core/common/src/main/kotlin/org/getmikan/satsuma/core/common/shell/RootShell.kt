package org.getmikan.satsuma.core.common.shell

import kotlin.time.Duration

/** Runs one [RootCommand] as root. */
interface RootShell {
    /**
     * @throws RootShellException.Unavailable when su cannot be started or read
     * @throws RootShellException.TimedOut when the command outlives [timeout]
     */
    suspend fun run(command: RootCommand, timeout: Duration): ShellResult
}
