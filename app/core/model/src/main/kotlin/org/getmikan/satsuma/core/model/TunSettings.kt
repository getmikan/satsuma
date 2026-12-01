package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class TunSettings(
    @SerialName("stack")
    val stack: TunStack = TunStack.MIXED,
    @SerialName("congestion_controller")
    val congestionController: CongestionController = CongestionController.BBR,
)
