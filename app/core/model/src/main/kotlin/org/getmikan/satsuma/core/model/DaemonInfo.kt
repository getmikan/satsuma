package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

@Serializable
data class DaemonInfo(
    @SerialName("version")
    val version: String = "",
    @SerialName("commit")
    val commit: String = "",
    @SerialName("api_version")
    val apiVersion: Int = 1,
    @SerialName("pid")
    val pid: Int = 0,
    @SerialName("started_at")
    @Serializable(with = InstantSerializer::class)
    val startedAt: Instant = Instant.EPOCH,
    @SerialName("age_key_configured")
    val ageKeyConfigured: Boolean = false,
)
