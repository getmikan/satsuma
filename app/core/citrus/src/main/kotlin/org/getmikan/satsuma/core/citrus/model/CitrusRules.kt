package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** GET /rules. */
@Serializable
internal data class CitrusRules(
    @SerialName("rules")
    val rules: List<CitrusRule> = emptyList(),
)
