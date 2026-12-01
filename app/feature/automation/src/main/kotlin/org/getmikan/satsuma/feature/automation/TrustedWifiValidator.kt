package org.getmikan.satsuma.feature.automation

import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.TrustedWifi

/**
 * Client-side checks of a trusted network against the IPC contract; the daemon repeats them.
 * A trusted network lets locked apps bypass the proxy, so anything that does not name one real
 * access point is refused.
 */
object TrustedWifiValidator {
    /** What Android reports when it cannot or will not tell the SSID. */
    private const val UNKNOWN_SSID = "<unknown ssid>"

    /**
     * Addresses that name no single access point: all zeros, broadcast, and 02:00:00:00:00:00,
     * which Android returns in place of the real BSSID. Trusting one of them would trust every
     * network with the same SSID.
     */
    private val NON_ACCESS_POINT_BSSIDS = setOf("00:00:00:00:00:00", "ff:ff:ff:ff:ff:ff", "02:00:00:00:00:00")

    fun validate(ssid: String, bssid: String, label: String, existing: List<TrustedWifi>): TrustedWifiCheck {
        if (!ssidValid(ssid)) return TrustedWifiCheck.Invalid(TrustedWifiProblem.INVALID_SSID)
        val normalizedBssid = ContractPatterns.normalizeBssid(bssid)?.takeIf { it !in NON_ACCESS_POINT_BSSIDS }
            ?: return TrustedWifiCheck.Invalid(TrustedWifiProblem.INVALID_BSSID)
        val trimmedLabel = label.trim()
        if (!labelFits(trimmedLabel)) return TrustedWifiCheck.Invalid(TrustedWifiProblem.LABEL_TOO_LONG)
        if (existing.any { it.ssid == ssid && it.bssid == normalizedBssid }) {
            return TrustedWifiCheck.Invalid(TrustedWifiProblem.DUPLICATE_NETWORK)
        }
        if (existing.size >= ContractPatterns.MAX_TRUSTED_WIFI) return TrustedWifiCheck.Invalid(TrustedWifiProblem.LIMIT_REACHED)
        return TrustedWifiCheck.Valid(TrustedWifi(ssid = ssid, bssid = normalizedBssid, label = trimmedLabel))
    }

    /** The contract counts the label in characters (code points), the SSID in UTF-8 bytes. */
    fun labelFits(label: String): Boolean = label.codePointCount(0, label.length) <= ContractPatterns.MAX_LABEL_LENGTH

    private fun ssidValid(ssid: String): Boolean =
        ssid.isNotEmpty() && ssid != UNKNOWN_SSID && ssid.toByteArray(Charsets.UTF_8).size <= ContractPatterns.MAX_SSID_BYTES
}
