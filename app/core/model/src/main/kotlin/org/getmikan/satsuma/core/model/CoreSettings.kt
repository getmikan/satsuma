package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CoreSettings(
    @SerialName("log_level")
    val logLevel: LogLevel = LogLevel.INFO,
    @SerialName("ca_roots")
    val caRoots: CaRoots = CaRoots.BOTH,
    @SerialName("bittorrent_direct")
    val bittorrentDirect: Boolean = false,
    @SerialName("desync")
    val desync: DesyncSettings = DesyncSettings(),
)
