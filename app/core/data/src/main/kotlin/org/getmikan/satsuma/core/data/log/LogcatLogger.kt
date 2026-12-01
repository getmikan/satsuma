package org.getmikan.satsuma.core.data.log

import android.util.Log
import org.getmikan.satsuma.core.common.log.Logger

/** [Logger] on logcat; callers pass only safe text (see Logger). */
class LogcatLogger : Logger {
    override fun info(tag: String, message: String) {
        Log.i(PREFIX + tag, message)
    }

    override fun warn(tag: String, message: String) {
        Log.w(PREFIX + tag, message)
    }

    private companion object {
        const val PREFIX = "Satsuma/"
    }
}
