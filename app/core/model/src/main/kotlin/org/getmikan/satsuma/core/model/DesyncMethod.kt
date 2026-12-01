package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Preset of the Citrus desync outbound. */
@Serializable
enum class DesyncMethod {
    @SerialName("tlsrec")
    TLSREC,
    @SerialName("split")
    SPLIT,
    @SerialName("disorder")
    DISORDER,
    @SerialName("fake")
    FAKE,
}
