package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ProfileList(
    @SerialName("profiles")
    val profiles: List<ProfileInfo> = emptyList(),
)
