package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Data of a chain.health event; the failed hop is empty while the chain is alive. */
@Serializable
data class ChainHealth(
    @SerialName("chain")
    val chain: String = "",
    @SerialName("alive")
    val alive: Boolean = false,
    @SerialName("failedHop")
    val failedHop: String = "",
    @SerialName("position")
    val position: Int = 0,
    @SerialName("error")
    val error: String = "",
)
