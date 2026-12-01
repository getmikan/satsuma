package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class DefaultRoute(
    @SerialName("iface")
    val iface: String = "",
    @SerialName("gateway")
    val gateway: String = "",
)
