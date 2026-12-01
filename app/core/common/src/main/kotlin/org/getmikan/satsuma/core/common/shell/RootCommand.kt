package org.getmikan.satsuma.core.common.shell

import org.getmikan.satsuma.core.model.SatsumaContract

/**
 * The only command lines the app runs as root. su hands the line to a shell as is, so it is a
 * closed set of contract constants: no user input can ever reach it.
 */
enum class RootCommand(val line: String) {
    AUTH_ISSUE(SatsumaContract.AUTH_ISSUE_COMMAND),
}
