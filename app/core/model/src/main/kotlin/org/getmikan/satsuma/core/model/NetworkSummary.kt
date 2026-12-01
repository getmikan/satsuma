package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class NetworkSummary(
    @SerialName("default_iface")
    val defaultIface: String = "",
    @SerialName("wifi_ssid")
    val wifiSsid: String = "",
    @SerialName("on_trusted_wifi")
    val onTrustedWifi: Boolean = false,
    @SerialName("hotspot_active")
    val hotspotActive: Boolean = false,
)
