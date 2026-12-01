package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Progress of core.update. */
@Serializable
enum class CoreUpdateState {
    @SerialName("started")
    STARTED,
    @SerialName("done")
    DONE,
    @SerialName("failed")
    FAILED,
}
