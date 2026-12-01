package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class AutomationSettings(
    @SerialName("pause_on_trusted_wifi")
    val pauseOnTrustedWifi: Boolean = false,
)
