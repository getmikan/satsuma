package org.getmikan.satsuma.core.common.shell

/** Outcome of a finished root command. [stdout] may carry secrets, so [toString] leaves it out. */
class ShellResult(
    val exitCode: Int,
    val stdout: String,
    val stderr: String,
) {
    override fun toString(): String = "ShellResult(exitCode=$exitCode)"
}
