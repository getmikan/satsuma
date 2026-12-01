package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Connected Wi-Fi as read by the root daemon (no location permission needed). */
@Serializable
data class WifiInfo(
    @SerialName("iface")
    val iface: String = "",
    @SerialName("ssid")
    val ssid: String = "",
    @SerialName("bssid")
    val bssid: String = "",
    @SerialName("default_route")
    val defaultRoute: Boolean = false,
)
