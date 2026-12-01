package org.getmikan.satsuma.core.common.shell

import java.io.IOException
import kotlin.time.Duration

/** Why a [RootShell] command did not produce a [ShellResult]. */
sealed class RootShellException(message: String, cause: Throwable? = null) : Exception(message, cause) {
    /** su is not on PATH (no root, or the root manager hides it from this app) or its pipes failed. */
    class Unavailable(cause: IOException) : RootShellException("su could not be run", cause)

    /** No answer in time: usually the root prompt was left open. The process is killed. */
    class TimedOut(timeout: Duration) : RootShellException("root command timed out after $timeout")
}
