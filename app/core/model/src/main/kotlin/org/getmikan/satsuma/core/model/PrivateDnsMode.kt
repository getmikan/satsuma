package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Android Private DNS mode. */
@Serializable
enum class PrivateDnsMode {
    @SerialName("off")
    OFF,
    @SerialName("opportunistic")
    OPPORTUNISTIC,
    @SerialName("hostname")
    HOSTNAME,
    @SerialName("unknown")
    UNKNOWN,
}
