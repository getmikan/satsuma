package org.getmikan.satsuma.core.common.shell

import java.io.IOException

/** Starts `su -c <line>`; tests replace it to drive a fake [Process]. */
fun interface SuProcessLauncher {
    @Throws(IOException::class)
    fun launch(line: String): Process

    companion object {
        private const val SU = "su"
        private const val COMMAND_FLAG = "-c"

        val System = SuProcessLauncher { line -> ProcessBuilder(SU, COMMAND_FLAG, line).start() }
    }
}
