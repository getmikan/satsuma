package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.model.CitrusMode

data class ProxyOverview(
    val mode: CitrusMode,
    val groups: List<ProxyGroup>,
)
