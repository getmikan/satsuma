package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class HotspotInfo(
    @SerialName("active")
    val active: Boolean = false,
    @SerialName("ifaces")
    val ifaces: List<String> = emptyList(),
    @SerialName("cidrs")
    val cidrs: List<String> = emptyList(),
)
