package org.getmikan.satsuma.feature.automation

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.TrustedWifi

class TrustedWifiValidatorTest {
    private val bssid = "aa:bb:cc:dd:ee:ff"

    private fun invalid(ssid: String, bssid: String, label: String = "", existing: List<TrustedWifi> = emptyList()): TrustedWifiProblem =
        assertIs<TrustedWifiCheck.Invalid>(TrustedWifiValidator.validate(ssid, bssid, label, existing)).problem

    private fun valid(ssid: String, bssid: String, label: String = "", existing: List<TrustedWifi> = emptyList()): TrustedWifi =
        assertIs<TrustedWifiCheck.Valid>(TrustedWifiValidator.validate(ssid, bssid, label, existing)).wifi

    @Test
    fun normalizesBssidAndTrimsTheLabel() {
        assertEquals(TrustedWifi("Home", bssid, "Flat"), valid("Home", " AA:BB:CC:DD:EE:FF ", " Flat "))
    }

    @Test
    fun ssidLimitIsMeasuredInBytes() {
        // 16 Cyrillic letters are 32 bytes; one more is over the limit.
        valid("ж".repeat(16), bssid)
        assertEquals(TrustedWifiProblem.INVALID_SSID, invalid("ж".repeat(17), bssid))
    }

    @Test
    fun ssidThatAndroidCouldNotReadIsRefused() {
        assertEquals(TrustedWifiProblem.INVALID_SSID, invalid("", bssid))
        assertEquals(TrustedWifiProblem.INVALID_SSID, invalid("<unknown ssid>", bssid))
    }

    @Test
    fun malformedBssidIsRefused() {
        listOf("aa:bb:cc:dd:ee", "aabbccddeeff", "aa-bb-cc-dd-ee-ff", "gg:bb:cc:dd:ee:ff", "").forEach {
            assertEquals(TrustedWifiProblem.INVALID_BSSID, invalid("Home", it), it)
        }
    }

    @Test
    fun addressesOfNoSingleAccessPointAreRefused() {
        listOf("00:00:00:00:00:00", "FF:FF:FF:FF:FF:FF", "02:00:00:00:00:00").forEach {
            assertEquals(TrustedWifiProblem.INVALID_BSSID, invalid("Home", it), it)
        }
    }

    @Test
    fun labelLimitCountsCharactersNotBytes() {
        val emoji = "🍊"
        valid("Home", bssid, label = emoji.repeat(ContractPatterns.MAX_LABEL_LENGTH))
        assertEquals(TrustedWifiProblem.LABEL_TOO_LONG, invalid("Home", bssid, label = emoji.repeat(ContractPatterns.MAX_LABEL_LENGTH + 1)))
        assertTrue(TrustedWifiValidator.labelFits("ж".repeat(ContractPatterns.MAX_LABEL_LENGTH)))
    }

    @Test
    fun sameSsidWithAnotherAccessPointIsNotADuplicate() {
        val existing = listOf(TrustedWifi("Home", bssid, ""))

        assertEquals(TrustedWifiProblem.DUPLICATE_NETWORK, invalid("Home", "AA:BB:CC:DD:EE:FF", existing = existing))
        valid("Home", "aa:bb:cc:dd:ee:00", existing = existing)
    }

    @Test
    fun listHasALimit() {
        val full = List(ContractPatterns.MAX_TRUSTED_WIFI) { TrustedWifi("net$it", "00:00:00:00:01:%02x".format(it), "") }

        assertEquals(TrustedWifiProblem.LIMIT_REACHED, invalid("Home", bssid, existing = full))
        valid("Home", bssid, existing = full.drop(1))
    }
}
