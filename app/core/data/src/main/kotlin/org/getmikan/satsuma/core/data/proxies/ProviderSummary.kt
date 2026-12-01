package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.model.ProviderSubscriptionInfo

/** A proxy provider that can be updated (HTTP or File). */
data class ProviderSummary(
    val name: String,
    val vehicleType: String,
    val proxyCount: Int,
    val subscription: ProviderSubscriptionInfo?,
)
