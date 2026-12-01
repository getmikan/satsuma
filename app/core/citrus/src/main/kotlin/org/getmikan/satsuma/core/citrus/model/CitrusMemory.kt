package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A /memory message: bytes in use and the Go memory limit (0 when unlimited). */
@Serializable
data class CitrusMemory(
    @SerialName("inuse")
    val inUse: Long = 0L,
    @SerialName("oslimit")
    val limit: Long = 0L,
)
