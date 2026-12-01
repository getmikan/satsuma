package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

@Serializable
data class ProfileInfo(
    @SerialName("id")
    val id: String = "",
    @SerialName("name")
    val name: String = "",
    @SerialName("sha256")
    val sha256: String = "",
    @SerialName("size_bytes")
    val sizeBytes: Long = 0L,
    @SerialName("updated_at")
    @Serializable(with = InstantSerializer::class)
    val updatedAt: Instant = Instant.EPOCH,
    @SerialName("active")
    val active: Boolean = false,
)
