package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Where a log line comes from. */
@Serializable
enum class LogSource {
    @SerialName("daemon")
    DAEMON,
    @SerialName("citrus")
    CITRUS,
}
