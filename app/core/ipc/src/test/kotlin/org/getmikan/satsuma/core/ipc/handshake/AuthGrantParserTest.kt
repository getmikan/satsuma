package org.getmikan.satsuma.core.ipc.handshake

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import org.getmikan.satsuma.core.ipc.fake.Grants
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.rpc.SatsumaJson

class AuthGrantParserTest {
    private val json = SatsumaJson.default

    private fun parse(stdout: String) = AuthGrantParser.parse(json, stdout, Grants.NOW)

    @Test
    fun readsTheGrantLine() {
        val grant = assertNotNull(parse(Grants.line(port = PORT) + "\n"))

        assertEquals(PORT, grant.port)
        assertEquals(Grants.TOKEN_A, grant.token)
        assertEquals(10_321, grant.appId)
    }

    @Test
    fun skipsLeadingBlankLines() {
        assertNotNull(parse("\n  \n" + Grants.line(port = PORT)))
    }

    @Test
    fun rejectsGarbageAndEmptyOutput() {
        assertNull(parse(""))
        assertNull(parse("not json"))
        assertNull(parse("{\"port\":"))
    }

    @Test
    fun rejectsGrantsOutsideTheContract() {
        assertNull(parse(Grants.line(port = 0)), "port 0")
        assertNull(parse(Grants.line(port = 70_000)), "port above 65535")
        assertNull(parse(Grants.line(port = PORT, token = "short")), "token length")
        assertNull(parse(Grants.line(port = PORT, token = "!".repeat(43))), "token alphabet")
        assertNull(parse(Grants.line(port = PORT, appId = 1_000)), "system app id")
        assertNull(parse(Grants.line(port = PORT, expiresAt = Grants.NOW)), "expired")
    }

    @Test
    fun rejectsABrokenTimestamp() {
        val line = Grants.line(port = PORT).replace(Grants.NOW.plusSeconds(86_400).toString(), "tomorrow")

        assertNull(parse(line))
    }

    private companion object {
        const val PORT = SatsumaContract.DEFAULT_APP_PORT
    }
}
