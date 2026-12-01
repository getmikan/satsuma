package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class Dropped(
    @SerialName("count")
    val count: Long = 0L,
)
