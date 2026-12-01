package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A trusted home network: SSID and BSSID must both match. */
@Serializable
data class TrustedWifi(
    @SerialName("ssid")
    val ssid: String = "",
    @SerialName("bssid")
    val bssid: String = "",
    @SerialName("label")
    val label: String = "",
)
