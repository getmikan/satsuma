package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class AuthIssueParams(
    @SerialName("package")
    val packageName: String = "",
)
