package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Classification of a network interface. */
@Serializable
enum class InterfaceKind {
    @SerialName("wifi")
    WIFI,
    @SerialName("cellular")
    CELLULAR,
    @SerialName("ethernet")
    ETHERNET,
    @SerialName("tether")
    TETHER,
    @SerialName("vpn")
    VPN,
    @SerialName("tun")
    TUN,
    @SerialName("loopback")
    LOOPBACK,
    @SerialName("other")
    OTHER,
}
