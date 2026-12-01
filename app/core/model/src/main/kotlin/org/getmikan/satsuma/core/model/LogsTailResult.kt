package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class LogsTailResult(
    @SerialName("lines")
    val lines: List<LogLine> = emptyList(),
)
