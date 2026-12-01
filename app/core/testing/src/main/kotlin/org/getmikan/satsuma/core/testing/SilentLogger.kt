package org.getmikan.satsuma.core.testing

import org.getmikan.satsuma.core.common.log.Logger

/** For tests that check behaviour, not log lines. */
object SilentLogger : Logger {
    override fun info(tag: String, message: String) = Unit

    override fun warn(tag: String, message: String) = Unit
}
