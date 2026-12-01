package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class GuardSettings(
    @SerialName("enabled")
    val enabled: Boolean = true,
    @SerialName("locked")
    val locked: List<LockedApp> = emptyList(),
)
