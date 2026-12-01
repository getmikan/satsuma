package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ProfileContent(
    @SerialName("info")
    val info: ProfileInfo = ProfileInfo(),
    @SerialName("content")
    val content: String = "",
) {
    override fun toString(): String = "ProfileContent(info=$info, content=${Redaction.content(content)})"
}
