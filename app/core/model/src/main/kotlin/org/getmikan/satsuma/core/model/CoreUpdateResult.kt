package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CoreUpdateResult(
    @SerialName("started")
    val started: Boolean = false,
    @SerialName("message")
    val message: String = "",
)
