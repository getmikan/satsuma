package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** GET /proxies. */
@Serializable
internal data class CitrusProxies(
    @SerialName("proxies")
    val proxies: Map<String, CitrusProxy> = emptyMap(),
)
