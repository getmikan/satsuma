package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Which apps are proxied. */
@Serializable
enum class SplitMode {
    @SerialName("all")
    ALL,
    @SerialName("include")
    INCLUDE,
    @SerialName("exclude")
    EXCLUDE,
}
