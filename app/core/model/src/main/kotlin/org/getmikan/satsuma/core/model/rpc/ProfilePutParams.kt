package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.Redaction

/** Empty id creates a new profile; a non-empty id must exist (-32030 otherwise). */
@Serializable
data class ProfilePutParams(
    @SerialName("id")
    val id: String = "",
    @SerialName("name")
    val name: String = "",
    @SerialName("content")
    val content: String = "",
) {
    override fun toString(): String = "ProfilePutParams(id=$id, name=$name, content=${Redaction.content(content)})"
}
