package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PrivateDns(
    @SerialName("mode")
    val mode: PrivateDnsMode = PrivateDnsMode.UNKNOWN,
    @SerialName("hostname")
    val hostname: String = "",
)
