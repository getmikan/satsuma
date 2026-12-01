package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** GET /providers/proxies. */
@Serializable
internal data class CitrusProviders(
    @SerialName("providers")
    val providers: Map<String, CitrusProvider> = emptyMap(),
)
