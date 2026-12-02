package org.getmikan.satsuma.core.data.proxies

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.GroupKind

class ProfileGroupsTest {
    @Test
    fun groupsComeInProfileOrderWithTheirMembers() {
        val overview = ProfileGroups.read(PROFILE)!!

        assertEquals(CitrusMode.RULE, overview.mode)
        assertEquals(listOf("VPN", "Auto", "Hops"), overview.groups.map { it.name }, "hidden groups are left out")
        val vpn = overview.groups.first()
        assertEquals(GroupKind.SELECTOR, vpn.kind)
        assertEquals(listOf("Auto", "nl-xhttp", "de-reality", "DIRECT"), vpn.members.map { it.name })
        assertEquals(listOf("", "vless", "vless", "Direct"), vpn.members.map { it.type })
        assertEquals(listOf(true, false, false, false), vpn.members.map { it.isGroup })
        assertEquals("Auto", vpn.now, "a selector starts on its first member")
        assertEquals(CitrusApiClient.DEFAULT_TEST_URL, vpn.testUrl)
    }

    @Test
    fun includeAllTakesTheProxiesItsFiltersLetThrough() {
        val auto = ProfileGroups.read(PROFILE)!!.groups.single { it.name == "Auto" }

        assertEquals(GroupKind.URL_TEST, auto.kind)
        assertEquals(listOf("nl-xhttp", "nl-backup"), auto.members.map { it.name })
        assertNull(auto.now, "only the core knows the fastest member")
        assertEquals("https://cp.cloudflare.com/generate_204", auto.testUrl)
    }

    @Test
    fun aRememberedChoiceIsShownWhileItIsStillAMember() {
        val chosen = ProfileGroups.read(PROFILE, mapOf("VPN" to "de-reality"))!!.groups.first()
        val gone = ProfileGroups.read(PROFILE, mapOf("VPN" to "removed-node"))!!.groups.first()

        assertEquals("de-reality", chosen.now)
        assertEquals("Auto", gone.now)
    }

    @Test
    fun mergeKeysAndFlowStyleAreRead() {
        val overview = ProfileGroups.read(
            """
            mode: Global
            proxies:
              - {name: a, type: trojan, server: a.example.com, port: 443}
            base: &base
              type: select
            proxy-groups:
              - <<: *base
                name: Pick
                proxies: [a, REJECT]
            """.trimIndent(),
        )!!

        assertEquals(CitrusMode.GLOBAL, overview.mode)
        val pick = overview.groups.single()
        assertEquals(GroupKind.SELECTOR, pick.kind)
        assertEquals(listOf("trojan", "Reject"), pick.members.map { it.type })
    }

    @Test
    fun whatIsNotAProfileGivesNoGroups() {
        assertNull(ProfileGroups.read("proxies: [unclosed"))
        assertNull(ProfileGroups.read("- just\n- a list\n"))
        assertEquals(emptyList(), ProfileGroups.read("port: 7890\n")!!.groups)
    }

    private companion object {
        // Placeholder servers and ids: a profile shaped like a panel's (VLESS over XHTTP included).
        val PROFILE = """
            mixed-port: 7890
            proxies:
              - name: nl-xhttp
                type: vless
                server: cdn.example.com
                port: 443
                uuid: 00000000-0000-4000-8000-000000000000
                network: xhttp
                tls: true
                xhttp-opts:
                  mode: packet-up
                  uplink-http-method: GET
                  reuse-settings:
                    max-connections: '4'
              - {name: de-reality, type: vless, server: de.example.com, port: 443, uuid: 00000000-0000-4000-8000-000000000001}
              - {name: nl-backup, type: vless, server: nl2.example.com, port: 443, uuid: 00000000-0000-4000-8000-000000000002}
            proxy-groups:
              - name: VPN
                type: select
                proxies: [Auto, nl-xhttp, de-reality, DIRECT, Auto]
              - name: Auto
                type: url-test
                url: https://cp.cloudflare.com/generate_204
                include-all: true
                filter: "^nl"
                use: [panel]
              - name: Hops
                type: chain
                proxies: [de-reality, nl-xhttp]
              - name: Hidden
                type: select
                hidden: true
                proxies: [DIRECT]
              - name: Old
                type: relay
                proxies: [DIRECT]
            rules:
              - MATCH,VPN
        """.trimIndent()
    }
}
