package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

@Serializable
data class LogLine(
    @SerialName("time")
    @Serializable(with = InstantSerializer::class)
    val time: Instant = Instant.EPOCH,
    @SerialName("level")
    val level: LogLevel = LogLevel.INFO,
    @SerialName("source")
    val source: LogSource = LogSource.DAEMON,
    @SerialName("message")
    val message: String = "",
)
