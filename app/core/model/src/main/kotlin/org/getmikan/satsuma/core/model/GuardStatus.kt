package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/** Live state of the Anti-Leak Lock. */
@Serializable
data class GuardStatus(
    @SerialName("enabled")
    val enabled: Boolean = false,
    @SerialName("active")
    val active: Boolean = false,
    @SerialName("locked")
    val locked: List<LockedAppStatus> = emptyList(),
    @SerialName("trusted_home_active")
    val trustedHomeActive: Boolean = false,
    @SerialName("active_tun_ifaces")
    val activeTunIfaces: List<String> = emptyList(),
    @SerialName("blocked_packets")
    val blockedPackets: Long = 0L,
    @SerialName("blocked_bytes")
    val blockedBytes: Long = 0L,
    @SerialName("updated_at")
    @Serializable(with = InstantSerializer::class)
    val updatedAt: Instant = Instant.EPOCH,
)
