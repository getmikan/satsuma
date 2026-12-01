package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class DesyncSettings(
    @SerialName("enabled")
    val enabled: Boolean = false,
    @SerialName("method")
    val method: DesyncMethod = DesyncMethod.TLSREC,
    @SerialName("domains")
    val domains: List<String> = emptyList(),
)
