package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** GET /proxies/{name}/delay. */
@Serializable
internal data class ProxyDelay(
    @SerialName("delay")
    val delay: Int = 0,
)
