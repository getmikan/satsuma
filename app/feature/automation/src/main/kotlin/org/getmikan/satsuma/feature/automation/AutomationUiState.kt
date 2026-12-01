package org.getmikan.satsuma.feature.automation

import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.TrustedWifi
import org.getmikan.satsuma.core.model.WifiInfo
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class AutomationUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    /** Null while the daemon settings load. */
    val settings: Settings? = null,
    /** Null until the daemon reports the network it is on. */
    val network: NetworkSnapshot? = null,
    val pendingSaves: Int = 0,
    val notice: Notice? = null,
) {
    val saving: Boolean
        get() = pendingSaves > 0

    val trustedWifi: List<TrustedWifi>
        get() = settings?.trustedWifi.orEmpty()

    /** The Wi-Fi the daemon reports, when it can name both the SSID and the BSSID. */
    val currentWifi: WifiInfo?
        get() = network?.wifi?.takeIf { it.ssid.isNotEmpty() && it.bssid.isNotEmpty() }

    val currentWifiTrusted: Boolean
        get() {
            val wifi = currentWifi ?: return false
            val bssid = ContractPatterns.normalizeBssid(wifi.bssid)
            return trustedWifi.any { it.ssid == wifi.ssid && it.bssid == bssid }
        }

    /** Private DNS pinned to a provider hostname: Android never falls back to port 53 then. */
    val privateDnsStrict: Boolean
        get() = network?.privateDns?.mode == PrivateDnsMode.HOSTNAME
}
