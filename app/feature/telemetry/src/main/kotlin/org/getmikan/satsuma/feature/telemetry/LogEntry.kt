package org.getmikan.satsuma.feature.telemetry

import java.time.Instant
import org.getmikan.satsuma.core.citrus.model.CitrusLogMessage
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.LogLine

/** A log line of the daemon or the core, whichever way it arrived; [time] is null for live core lines. */
data class LogEntry(val level: LogLevel, val message: String, val time: Instant?) {
    companion object {
        private val CITRUS_LEVELS = mapOf(
            "debug" to LogLevel.DEBUG,
            "info" to LogLevel.INFO,
            "warning" to LogLevel.WARNING,
            "error" to LogLevel.ERROR,
        )

        fun of(line: LogLine) = LogEntry(line.level, line.message, line.time)

        fun of(message: CitrusLogMessage) = LogEntry(CITRUS_LEVELS[message.type.lowercase()] ?: LogLevel.INFO, message.payload, null)
    }
}
