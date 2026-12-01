package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A rule of GET /rules in match order. */
@Serializable
data class CitrusRule(
    @SerialName("index")
    val index: Int = 0,
    @SerialName("type")
    val type: String = "",
    @SerialName("payload")
    val payload: String = "",
    @SerialName("proxy")
    val proxy: String = "",
    @SerialName("extra")
    val extra: RuleStats? = null,
)
