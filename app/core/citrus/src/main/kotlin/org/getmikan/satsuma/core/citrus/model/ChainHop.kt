package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A hop of a chain group, counted from 1; [alive] is null when the last check could not tell. */
@Serializable
data class ChainHop(
    @SerialName("name")
    val name: String = "",
    @SerialName("position")
    val position: Int = 0,
    @SerialName("alive")
    val alive: Boolean? = null,
)
