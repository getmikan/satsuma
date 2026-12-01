package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Whole daemon configuration; settings.update replaces it with compare-and-swap on revision. */
@Serializable
data class Settings(
    @SerialName("revision")
    val revision: Long = 0L,
    @SerialName("autostart")
    val autostart: Boolean = false,
    @SerialName("mode")
    val mode: ProxyMode = ProxyMode.TPROXY,
    @SerialName("active_profile_id")
    val activeProfileId: String = "",
    @SerialName("split")
    val split: SplitSettings = SplitSettings(),
    @SerialName("guard")
    val guard: GuardSettings = GuardSettings(),
    @SerialName("trusted_wifi")
    val trustedWifi: List<TrustedWifi> = emptyList(),
    @SerialName("automation")
    val automation: AutomationSettings = AutomationSettings(),
    @SerialName("hotspot")
    val hotspot: HotspotSettings = HotspotSettings(),
    @SerialName("dns")
    val dns: DnsSettings = DnsSettings(),
    @SerialName("ipv6")
    val ipv6: Ipv6Settings = Ipv6Settings(),
    @SerialName("tun")
    val tun: TunSettings = TunSettings(),
    @SerialName("core")
    val core: CoreSettings = CoreSettings(),
)
