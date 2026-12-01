package org.getmikan.satsuma.core.model.event

import java.time.Instant
import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/**
 * An event of the Citrus GET /events stream forwarded by the daemon as is:
 * config.reload, provider.update, chain.health, inbound.state and others.
 */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class CitrusEvent(
    @SerialName("type")
    val type: String,
    @SerialName("time")
    @Serializable(with = InstantSerializer::class)
    val time: Instant,
    @SerialName("data")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val data: JsonObject? = null,
)
