package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Citrus and daemon log level. */
@Serializable
enum class LogLevel {
    @SerialName("debug")
    DEBUG,
    @SerialName("info")
    INFO,
    @SerialName("warning")
    WARNING,
    @SerialName("error")
    ERROR,
    @SerialName("silent")
    SILENT,
}
