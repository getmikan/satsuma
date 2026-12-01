package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** LinkProperties of the default network, sent by the app. */
@Serializable
data class NetworkReport(
    @SerialName("interface")
    val interfaceName: String = "",
    @SerialName("dns_servers")
    val dnsServers: List<String> = emptyList(),
    @SerialName("private_dns")
    val privateDns: PrivateDns = PrivateDns(),
)
