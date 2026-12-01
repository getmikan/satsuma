package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

/** A message of the Citrus /events stream: chain.health, provider.update, config.reload and others. */
@Serializable
data class CitrusStreamEvent(
    @SerialName("type")
    val type: String = "",
    @SerialName("time")
    val time: String = "",
    @SerialName("data")
    val data: JsonObject? = null,
) {
    companion object {
        const val CHAIN_HEALTH = "chain.health"
    }
}
