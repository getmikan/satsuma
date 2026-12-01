package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.Redaction

@Serializable
data class ValidateParams(
    @SerialName("content")
    val content: String = "",
) {
    override fun toString(): String = "ValidateParams(content=${Redaction.content(content)})"
}
