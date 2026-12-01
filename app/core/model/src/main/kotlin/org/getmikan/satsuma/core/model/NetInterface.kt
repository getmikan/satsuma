package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class NetInterface(
    @SerialName("name")
    val name: String = "",
    @SerialName("index")
    val index: Int = 0,
    @SerialName("kind")
    val kind: InterfaceKind = InterfaceKind.OTHER,
    @SerialName("up")
    val up: Boolean = false,
    @SerialName("mtu")
    val mtu: Int = 0,
    @SerialName("addrs")
    val addrs: List<String> = emptyList(),
)
