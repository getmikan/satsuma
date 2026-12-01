package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Citrus TUN network stack. */
@Serializable
enum class TunStack {
    @SerialName("mixed")
    MIXED,
    @SerialName("system")
    SYSTEM,
    @SerialName("gvisor")
    GVISOR,
    @SerialName("mips")
    MIPS,
}
