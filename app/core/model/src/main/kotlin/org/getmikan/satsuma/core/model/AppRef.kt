package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** An app in an Android user. */
@Serializable
data class AppRef(
    @SerialName("package")
    val packageName: String = "",
    @SerialName("user_id")
    val userId: Int = 0,
)
