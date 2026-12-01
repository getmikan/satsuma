package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.model.GroupKind

/** A proxy group as the proxies screen shows it. */
data class ProxyGroup(
    val name: String,
    val kind: GroupKind,
    /** The member in use; null for load balancing. */
    val now: String?,
    val members: List<ProxyMember>,
    val testUrl: String,
    val chain: ChainStatus?,
)
