package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Result of citrus -t on a profile. */
@Serializable
data class ValidationResult(
    @SerialName("ok")
    val ok: Boolean = false,
    @SerialName("output")
    val output: String = "",
    @SerialName("duration_ms")
    val durationMs: Long = 0L,
)
