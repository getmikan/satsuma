package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class EngineInfo(
    @SerialName("backend")
    val backend: NetBackend = NetBackend.NONE,
    @SerialName("capabilities")
    val capabilities: Capabilities = Capabilities(),
)
