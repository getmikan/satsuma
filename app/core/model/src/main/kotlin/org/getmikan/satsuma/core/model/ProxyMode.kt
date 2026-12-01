package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Requested data plane. */
@Serializable
enum class ProxyMode {
    @SerialName("tproxy")
    TPROXY,
    @SerialName("tun")
    TUN,
    @SerialName("redirect")
    REDIRECT,
    @SerialName("mixed")
    MIXED,
}
