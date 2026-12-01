package org.getmikan.satsuma.feature.telemetry

import java.time.Instant
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.citrus.model.CitrusLogLevel
import org.getmikan.satsuma.core.citrus.model.CitrusLogMessage
import org.getmikan.satsuma.core.model.LogLevel

class LogFilterTest {
    @Test
    fun linesBelowTheMinimumAreHidden() {
        val filter = LogFilter(minimum = LogLevel.WARNING)

        assertFalse(filter.accepts(LogEntry(LogLevel.INFO, "ok", Instant.EPOCH)))
        assertTrue(filter.accepts(LogEntry(LogLevel.ERROR, "bad", null)))
        assertEquals(CitrusLogLevel.WARNING, filter.citrusLevel)
    }

    @Test
    fun coreLevelsAreRead() {
        assertEquals(LogLevel.WARNING, LogEntry.of(CitrusLogMessage(type = "warning", payload = "slow")).level)
        assertEquals(LogLevel.INFO, LogEntry.of(CitrusLogMessage(type = "trace", payload = "?")).level)
    }
}
