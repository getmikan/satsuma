package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ProfileRef(
    @SerialName("id")
    val id: String = "",
    @SerialName("name")
    val name: String = "",
)
