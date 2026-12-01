package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class AgeKeyResult(
    @SerialName("configured")
    val configured: Boolean = false,
)
