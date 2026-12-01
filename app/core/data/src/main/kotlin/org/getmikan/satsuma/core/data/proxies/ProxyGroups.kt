package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.CitrusProxy
import org.getmikan.satsuma.core.citrus.model.GroupKind

/** Turns GET /proxies into the groups the screen lists, in profile order. */
object ProxyGroups {
    /** The built-in selector that lists every group in the profile's order. */
    const val GLOBAL = "GLOBAL"

    /**
     * Visible groups in the order of GLOBAL (the profile order). GLOBAL itself only matters in
     * global mode, where it comes first.
     */
    fun ordered(proxies: Map<String, CitrusProxy>, mode: CitrusMode): List<ProxyGroup> {
        val order = proxies[GLOBAL]?.all.orEmpty().withIndex().associate { it.value to it.index }
        val groups = proxies.values
            .filter { it.groupKind != null && !it.hidden && it.name != GLOBAL }
            .sortedWith(compareBy<CitrusProxy> { order[it.name] ?: Int.MAX_VALUE }.thenBy { it.name })
        val global = proxies[GLOBAL]?.takeIf { mode == CitrusMode.GLOBAL }
        return listOfNotNull(global).plus(groups).mapNotNull { group(it, proxies) }
    }

    private fun group(proxy: CitrusProxy, proxies: Map<String, CitrusProxy>): ProxyGroup? {
        val kind = proxy.groupKind ?: return null
        return ProxyGroup(
            name = proxy.name,
            kind = kind,
            now = proxy.now?.takeIf(String::isNotEmpty),
            members = proxy.all.map { name -> member(name, proxies[name]) },
            testUrl = proxy.testUrl?.takeIf(String::isNotBlank) ?: CitrusApiClient.DEFAULT_TEST_URL,
            chain = if (kind == GroupKind.CHAIN) chainOf(proxy) else null,
        )
    }

    private fun member(name: String, proxy: CitrusProxy?) = ProxyMember(
        name = name,
        type = proxy?.type.orEmpty(),
        delay = proxy?.lastDelay,
        isGroup = proxy?.groupKind != null,
    )

    private fun chainOf(proxy: CitrusProxy) = ChainStatus(
        hops = proxy.hops,
        alive = proxy.chainAlive,
        failedHop = proxy.failedHop,
        failedPosition = proxy.failedHopPosition,
        error = proxy.chainError,
    )
}
