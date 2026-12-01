package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** GET /version; [core] is "citrus" for Citrus and absent for mihomo. */
@Serializable
data class CitrusVersion(
    @SerialName("version")
    val version: String = "",
    @SerialName("core")
    val core: String = MIHOMO,
) {
    companion object {
        const val MIHOMO = "mihomo"
    }
}
