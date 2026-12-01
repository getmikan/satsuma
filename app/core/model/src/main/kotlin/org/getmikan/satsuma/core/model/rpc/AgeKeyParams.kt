package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.Redaction

/** Empty key removes the stored age identity. */
@Serializable
data class AgeKeyParams(
    @SerialName("key")
    val key: String = "",
) {
    override fun toString(): String = "AgeKeyParams(key=${Redaction.SECRET})"
}
