package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Result of methods without a value. */
@Serializable
data class Ok(
    @SerialName("ok")
    val ok: Boolean = true,
)
