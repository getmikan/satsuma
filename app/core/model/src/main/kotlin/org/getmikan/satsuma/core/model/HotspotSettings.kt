package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class HotspotSettings(
    @SerialName("policy")
    val policy: HotspotPolicy = HotspotPolicy.BYPASS,
)
