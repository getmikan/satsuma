package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CoreUpdateProgress(
    @SerialName("target")
    val target: CoreUpdateTarget = CoreUpdateTarget.CORE,
    @SerialName("state")
    val state: CoreUpdateState = CoreUpdateState.STARTED,
    @SerialName("message")
    val message: String = "",
)
