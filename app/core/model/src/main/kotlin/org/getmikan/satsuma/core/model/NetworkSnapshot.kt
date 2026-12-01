package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/** Result of network.snapshot, payload of network.changed. */
@Serializable
data class NetworkSnapshot(
    @SerialName("taken_at")
    @Serializable(with = InstantSerializer::class)
    val takenAt: Instant = Instant.EPOCH,
    @SerialName("default_v4")
    val defaultV4: DefaultRoute? = null,
    @SerialName("default_v6")
    val defaultV6: DefaultRoute? = null,
    @SerialName("wifi")
    val wifi: WifiInfo? = null,
    @SerialName("interfaces")
    val interfaces: List<NetInterface> = emptyList(),
    @SerialName("hotspot")
    val hotspot: HotspotInfo = HotspotInfo(),
    @SerialName("dns_servers")
    val dnsServers: List<String> = emptyList(),
    @SerialName("private_dns")
    val privateDns: PrivateDns = PrivateDns(),
)
