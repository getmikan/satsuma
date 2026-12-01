package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class Ipv6Settings(
    @SerialName("proxy")
    val proxy: Boolean = true,
    @SerialName("leak_prevention")
    val leakPrevention: Boolean = true,
    @SerialName("exclude_ifaces")
    val excludeIfaces: List<String> = emptyList(),
)
