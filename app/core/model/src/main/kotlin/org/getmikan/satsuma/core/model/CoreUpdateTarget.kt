package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** What core.update downloads. */
@Serializable
enum class CoreUpdateTarget {
    @SerialName("core")
    CORE,
    @SerialName("ui")
    UI,
    @SerialName("geo")
    GEO,
}
