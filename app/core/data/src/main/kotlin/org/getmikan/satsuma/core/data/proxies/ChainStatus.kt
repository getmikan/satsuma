package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.model.ChainHop

/** Hop health of a chain group; [alive] is null before the first health check. */
data class ChainStatus(
    val hops: List<ChainHop>,
    val alive: Boolean?,
    val failedHop: String?,
    val failedPosition: Int?,
    val error: String?,
)
