package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** What happens to traffic of tethered clients. */
@Serializable
enum class HotspotPolicy {
    @SerialName("bypass")
    BYPASS,
    @SerialName("proxy")
    PROXY,
}
