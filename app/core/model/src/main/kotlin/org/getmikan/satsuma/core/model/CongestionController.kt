package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** TCP congestion controller of the mips stack. */
@Serializable
enum class CongestionController {
    @SerialName("bbr")
    BBR,
    @SerialName("bbr3")
    BBR3,
    @SerialName("cubic")
    CUBIC,
    @SerialName("reno")
    RENO,
}
