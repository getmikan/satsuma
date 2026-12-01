package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** An app under the Anti-Leak Lock. */
@Serializable
data class LockedApp(
    @SerialName("package")
    val packageName: String = "",
    @SerialName("user_id")
    val userId: Int = 0,
    @SerialName("allow_trusted_home")
    val allowTrustedHome: Boolean = false,
)
