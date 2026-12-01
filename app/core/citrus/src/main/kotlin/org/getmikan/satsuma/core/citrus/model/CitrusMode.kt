package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Tunnel mode of the core (GET and PATCH /configs). */
@Serializable
enum class CitrusMode {
    @SerialName("rule")
    RULE,

    @SerialName("global")
    GLOBAL,

    @SerialName("direct")
    DIRECT,
}
