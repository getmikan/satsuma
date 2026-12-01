package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A /logs message; [type] is the level (debug, info, warning, error). */
@Serializable
data class CitrusLogMessage(
    @SerialName("type")
    val type: String = "",
    @SerialName("payload")
    val payload: String = "",
)
