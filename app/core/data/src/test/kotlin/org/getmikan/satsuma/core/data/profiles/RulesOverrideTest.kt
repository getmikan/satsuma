package org.getmikan.satsuma.core.data.profiles

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue

class RulesOverrideTest {
    private val profile = """
        proxies: []
        rules:
          - DOMAIN-SUFFIX,ads.example,REJECT
          - MATCH,Proxy
    """.trimIndent()

    @Test
    fun rulesGoFirstBetweenMarkersWithTheProfileIndent() {
        val applied = RulesOverride.apply(profile, listOf("DOMAIN-SUFFIX,bank.example,DIRECT"))

        assertEquals(
            """
            proxies: []
            rules:
              # satsuma:overrides:begin
              - 'DOMAIN-SUFFIX,bank.example,DIRECT'
              # satsuma:overrides:end
              - DOMAIN-SUFFIX,ads.example,REJECT
              - MATCH,Proxy
            """.trimIndent(),
            applied,
        )
    }

    @Test
    fun applyingAgainReplacesTheBlock() {
        val once = RulesOverride.apply(profile, listOf("DOMAIN,a.example,DIRECT"))!!

        val twice = RulesOverride.apply(once, listOf("DOMAIN,b.example,DIRECT"))!!

        assertFalse("a.example" in twice)
        assertEquals(1, Regex("satsuma:overrides:begin").findAll(twice).count())
        assertEquals(profile, RulesOverride.apply(twice, emptyList()), "no rules restore the profile")
    }

    @Test
    fun aProfileWithoutRulesGetsAList() {
        val applied = RulesOverride.apply("proxies: []\n", listOf("MATCH,DIRECT"))

        assertEquals("proxies: []\nrules:\n  # satsuma:overrides:begin\n  - 'MATCH,DIRECT'\n  # satsuma:overrides:end\n", applied)
    }

    @Test
    fun quotesAreEscapedTheYamlWay() {
        val applied = RulesOverride.apply(profile, listOf("DOMAIN,it's.example,DIRECT"))!!

        assertTrue("- 'DOMAIN,it''s.example,DIRECT'" in applied)
    }

    @Test
    fun flowStyleListsAreRefused() {
        assertNull(RulesOverride.apply("rules: [MATCH,DIRECT]\n", listOf("DOMAIN,a.example,DIRECT")))
    }

    @Test
    fun onlyOneLineRulesOfTheRightShapeAreValid() {
        assertTrue(RulesOverride.isValidRule("DOMAIN-SUFFIX,example.org,DIRECT"))
        assertTrue(RulesOverride.isValidRule("AND,((DOMAIN,a.example),(NETWORK,UDP)),REJECT"))
        assertFalse(RulesOverride.isValidRule("domain,example.org,DIRECT"))
        assertFalse(RulesOverride.isValidRule("DOMAIN,a\n- MATCH,DIRECT"))
        assertFalse(RulesOverride.isValidRule("- DOMAIN,a.example,DIRECT"))
        assertFalse(RulesOverride.isValidRule("MATCH"))
    }
}
