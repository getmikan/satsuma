package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * A proxy or a group of GET /proxies. Groups fill [now] and [all]; chain groups also [hops] and,
 * after their first health check, [chainAlive] with the failed hop.
 */
@Serializable
data class CitrusProxy(
    @SerialName("name")
    val name: String = "",
    @SerialName("type")
    val type: String = "",
    @SerialName("now")
    val now: String? = null,
    @SerialName("all")
    val all: List<String> = emptyList(),
    @SerialName("history")
    val history: List<DelayRecord> = emptyList(),
    @SerialName("alive")
    val alive: Boolean = true,
    @SerialName("udp")
    val udp: Boolean = false,
    @SerialName("hidden")
    val hidden: Boolean = false,
    @SerialName("testUrl")
    val testUrl: String? = null,
    @SerialName("hops")
    val hops: List<ChainHop> = emptyList(),
    @SerialName("chainAlive")
    val chainAlive: Boolean? = null,
    @SerialName("failedHop")
    val failedHop: String? = null,
    @SerialName("failedHopPosition")
    val failedHopPosition: Int? = null,
    @SerialName("chainError")
    val chainError: String? = null,
) {
    /** The group kind, or null for a single proxy. */
    val groupKind: GroupKind? get() = GroupKind.of(type)

    /** Last measured delay in milliseconds; null when never tested or the last test failed. */
    val lastDelay: Int? get() = history.lastOrNull()?.delay?.takeIf { it > 0 }
}
