package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class IdParams(
    @SerialName("id")
    val id: String = "",
)
