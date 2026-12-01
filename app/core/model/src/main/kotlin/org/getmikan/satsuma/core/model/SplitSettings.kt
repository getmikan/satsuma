package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class SplitSettings(
    @SerialName("mode")
    val mode: SplitMode = SplitMode.ALL,
    @SerialName("apps")
    val apps: List<AppRef> = emptyList(),
)
