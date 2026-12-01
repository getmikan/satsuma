package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class LockedAppStatus(
    @SerialName("package")
    val packageName: String = "",
    @SerialName("user_id")
    val userId: Int = 0,
    @SerialName("uid")
    val uid: Long = 0L,
    @SerialName("allow_trusted_home")
    val allowTrustedHome: Boolean = false,
    @SerialName("resolved")
    val resolved: Boolean = false,
)
