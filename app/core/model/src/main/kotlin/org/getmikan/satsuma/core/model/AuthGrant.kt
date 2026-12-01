package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/** Printed by satsumad auth-issue; the token stays in memory only. */
@Serializable
data class AuthGrant(
    @SerialName("port")
    val port: Int = 0,
    @SerialName("token")
    val token: String = "",
    @SerialName("app_id")
    val appId: Int = 0,
    @SerialName("expires_at")
    @Serializable(with = InstantSerializer::class)
    val expiresAt: Instant = Instant.EPOCH,
) {
    override fun toString(): String =
        "AuthGrant(port=$port, token=${Redaction.SECRET}, appId=$appId, expiresAt=$expiresAt)"
}
