package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateTarget

@Serializable
data class CoreUpdateParams(
    @SerialName("target")
    val target: CoreUpdateTarget = CoreUpdateTarget.CORE,
    @SerialName("channel")
    val channel: CoreUpdateChannel = CoreUpdateChannel.RELEASE,
)
