package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Citrus release channel. */
@Serializable
enum class CoreUpdateChannel {
    @SerialName("release")
    RELEASE,
    @SerialName("main")
    MAIN,
    @SerialName("dev")
    DEV,
}
