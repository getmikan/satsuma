package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class InstalledPackage(
    @SerialName("package")
    val packageName: String = "",
    @SerialName("app_id")
    val appId: Int = 0,
    @SerialName("users")
    val users: List<Int> = emptyList(),
    @SerialName("system")
    val system: Boolean = false,
)
