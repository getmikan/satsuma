package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class DnsSettings(
    @SerialName("reject_dot_853")
    val rejectDot853: Boolean = true,
)
