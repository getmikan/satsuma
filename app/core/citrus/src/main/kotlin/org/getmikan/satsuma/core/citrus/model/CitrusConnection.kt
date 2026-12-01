package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A tracked connection; [chains] lists the proxies from the last hop back to the rule target. */
@Serializable
data class CitrusConnection(
    @SerialName("id")
    val id: String = "",
    @SerialName("metadata")
    val metadata: ConnectionMetadata = ConnectionMetadata(),
    @SerialName("upload")
    val upload: Long = 0L,
    @SerialName("download")
    val download: Long = 0L,
    @SerialName("chains")
    val chains: List<String> = emptyList(),
    @SerialName("rule")
    val rule: String = "",
    @SerialName("rulePayload")
    val rulePayload: String = "",
)
