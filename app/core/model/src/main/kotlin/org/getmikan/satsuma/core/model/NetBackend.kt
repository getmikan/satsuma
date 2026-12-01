package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Packet filter in use. */
@Serializable
enum class NetBackend {
    @SerialName("none")
    NONE,
    @SerialName("nftables")
    NFTABLES,
    @SerialName("iptables")
    IPTABLES,
}
