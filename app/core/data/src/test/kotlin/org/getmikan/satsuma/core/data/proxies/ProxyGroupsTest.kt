package org.getmikan.satsuma.core.data.proxies

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.ChainHop
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.CitrusProxy
import org.getmikan.satsuma.core.citrus.model.DelayRecord
import org.getmikan.satsuma.core.citrus.model.GroupKind

class ProxyGroupsTest {
    private val proxies = listOf(
        CitrusProxy(name = "GLOBAL", type = "Selector", now = "Auto", all = listOf("Proxy", "Auto", "Chain", "Hidden")),
        CitrusProxy(name = "Auto", type = "URLTest", now = "nl-1", all = listOf("nl-1", "de-1"), testUrl = "https://cp.example/204"),
        CitrusProxy(name = "Proxy", type = "Selector", now = "Auto", all = listOf("Auto", "nl-1")),
        CitrusProxy(
            name = "Chain",
            type = "Chain",
            all = listOf("de-1", "nl-1"),
            hops = listOf(ChainHop("de-1", 1, true), ChainHop("nl-1", 2, false)),
            chainAlive = false,
            failedHop = "nl-1",
            failedHopPosition = 2,
        ),
        CitrusProxy(name = "Hidden", type = "Selector", hidden = true, all = listOf("nl-1")),
        CitrusProxy(name = "nl-1", type = "Vless", history = listOf(DelayRecord(42))),
        CitrusProxy(name = "de-1", type = "Trojan", history = listOf(DelayRecord(0))),
    ).associateBy { it.name }

    @Test
    fun groupsFollowTheProfileOrderWithoutHiddenOnesOrGlobal() {
        val groups = ProxyGroups.ordered(proxies, CitrusMode.RULE)

        assertEquals(listOf("Proxy", "Auto", "Chain"), groups.map { it.name })
    }

    @Test
    fun globalComesFirstInGlobalMode() {
        assertEquals("GLOBAL", ProxyGroups.ordered(proxies, CitrusMode.GLOBAL).first().name)
    }

    @Test
    fun membersCarryDelaysAndNestedGroups() {
        val proxy = ProxyGroups.ordered(proxies, CitrusMode.RULE).first { it.name == "Proxy" }

        assertEquals(listOf(true, false), proxy.members.map { it.isGroup })
        assertEquals(42, proxy.members[1].delay)
        assertEquals(CitrusApiClient.DEFAULT_TEST_URL, proxy.testUrl, "a group without a test URL uses the default")
        assertNull(proxy.chain)
    }

    @Test
    fun chainsCarryTheirHopHealth() {
        val chain = ProxyGroups.ordered(proxies, CitrusMode.RULE).first { it.kind == GroupKind.CHAIN }

        assertEquals(false, chain.chain?.alive)
        assertEquals(2, chain.chain?.failedPosition)
        assertNull(chain.members.first().delay, "a failed test has no delay")
        assertEquals("https://cp.example/204", ProxyGroups.ordered(proxies, CitrusMode.RULE).first { it.name == "Auto" }.testUrl)
    }
}
