package org.getmikan.satsuma.core.model.event

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/** One message of the daemon GET /events stream before its payload is decoded. */
@Serializable
data class DaemonEventEnvelope(
    @SerialName("type")
    val type: String,
    @SerialName("time")
    @Serializable(with = InstantSerializer::class)
    val time: Instant,
    @SerialName("data")
    val data: JsonElement,
)
