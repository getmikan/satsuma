package org.getmikan.satsuma.feature.telemetry

import org.getmikan.satsuma.core.citrus.model.CitrusLogLevel
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.LogSource

/** Which log to read and the lowest level shown. */
data class LogFilter(val source: LogSource = LogSource.DAEMON, val minimum: LogLevel = LogLevel.INFO) {
    fun accepts(entry: LogEntry): Boolean = entry.level >= minimum

    /** The core filters its own stream by level. */
    val citrusLevel: CitrusLogLevel
        get() = when (minimum) {
            LogLevel.DEBUG -> CitrusLogLevel.DEBUG
            LogLevel.INFO -> CitrusLogLevel.INFO
            LogLevel.WARNING -> CitrusLogLevel.WARNING
            LogLevel.ERROR, LogLevel.SILENT -> CitrusLogLevel.ERROR
        }

    companion object {
        /** Levels offered in the filter; silent would show nothing. */
        val LEVELS = listOf(LogLevel.DEBUG, LogLevel.INFO, LogLevel.WARNING, LogLevel.ERROR)
    }
}
