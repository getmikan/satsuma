package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Kernel features found by the runtime probe. */
@Serializable
data class Capabilities(
    @SerialName("nftables")
    val nftables: Boolean = false,
    @SerialName("nft_tproxy")
    val nftTproxy: Boolean = false,
    @SerialName("nft_socket")
    val nftSocket: Boolean = false,
    @SerialName("iptables_restore")
    val iptablesRestore: Boolean = false,
    @SerialName("ip6tables_restore")
    val ip6tablesRestore: Boolean = false,
    @SerialName("xt_tproxy")
    val xtTproxy: Boolean = false,
    @SerialName("ipv6")
    val ipv6: Boolean = false,
    @SerialName("tun_device")
    val tunDevice: Boolean = false,
    @SerialName("kernel_release")
    val kernelRelease: String = "",
)
