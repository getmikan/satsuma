package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Hit counters of a rule. */
@Serializable
data class RuleStats(
    @SerialName("disabled")
    val disabled: Boolean = false,
    @SerialName("hitCount")
    val hitCount: Long = 0L,
)
