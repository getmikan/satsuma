package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Body of PUT /proxies/{group}. */
@Serializable
internal data class SelectProxyRequest(
    @SerialName("name")
    val name: String,
)
