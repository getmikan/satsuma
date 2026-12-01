package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A /traffic message: bytes per second over the last second and the totals. */
@Serializable
data class CitrusTraffic(
    @SerialName("up")
    val up: Long = 0L,
    @SerialName("down")
    val down: Long = 0L,
    @SerialName("upTotal")
    val upTotal: Long = 0L,
    @SerialName("downTotal")
    val downTotal: Long = 0L,
)
