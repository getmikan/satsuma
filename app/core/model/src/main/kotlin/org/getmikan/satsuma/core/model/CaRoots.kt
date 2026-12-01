package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Citrus tls.ca-roots. */
@Serializable
enum class CaRoots {
    @SerialName("both")
    BOTH,
    @SerialName("bundle")
    BUNDLE,
    @SerialName("system")
    SYSTEM,
}
