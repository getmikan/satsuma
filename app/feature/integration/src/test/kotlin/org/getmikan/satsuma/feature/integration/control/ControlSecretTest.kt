package org.getmikan.satsuma.feature.integration.control

import java.security.SecureRandom
import java.util.Base64
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotEquals
import kotlin.test.assertTrue

class ControlSecretTest {
    private val random = SecureRandom()

    @Test
    fun secretIs256BitsOfBase64Url() {
        val secret = ControlSecret.generate(random)

        assertTrue(Regex("^[A-Za-z0-9_-]{43}$").matches(secret), secret.length.toString())
        assertEquals(ControlSecret.BYTES, Base64.getUrlDecoder().decode(secret).size)
    }

    @Test
    fun everySecretIsNew() {
        val secrets = List(64) { ControlSecret.generate(random) }

        assertEquals(secrets.size, secrets.toSet().size)
    }

    @Test
    fun onlyTheExactSecretMatches() {
        val secret = ControlSecret.generate(random)

        assertTrue(ControlSecret.matches(secret, secret))
        assertTrue(ControlSecret.matches(secret, String(secret.toCharArray())))
        assertFalse(ControlSecret.matches(secret, secret.dropLast(1)))
        assertFalse(ControlSecret.matches(secret, secret + "A"))
        assertNotEquals(secret, ControlSecret.generate(random))
        assertFalse(ControlSecret.matches(secret, ControlSecret.generate(random)))
    }

    @Test
    fun missingValuesNeverMatch() {
        assertFalse(ControlSecret.matches(null, null))
        assertFalse(ControlSecret.matches("", ""))
        assertFalse(ControlSecret.matches(null, "x"))
        assertFalse(ControlSecret.matches("x", null))
        assertFalse(ControlSecret.matches("x", ""))
    }
}
