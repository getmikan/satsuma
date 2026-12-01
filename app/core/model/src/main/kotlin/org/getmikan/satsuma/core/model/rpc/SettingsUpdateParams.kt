package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.Settings

@Serializable
data class SettingsUpdateParams(
    @SerialName("settings")
    val settings: Settings = Settings(),
)
