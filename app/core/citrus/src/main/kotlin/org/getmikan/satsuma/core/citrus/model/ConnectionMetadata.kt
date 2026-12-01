package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Who and where of a connection; ports are strings in the controller JSON. */
@Serializable
data class ConnectionMetadata(
    @SerialName("network")
    val network: String = "",
    @SerialName("destinationIP")
    val destinationIp: String = "",
    @SerialName("destinationPort")
    val destinationPort: String = "",
    @SerialName("host")
    val host: String = "",
    @SerialName("sniffHost")
    val sniffHost: String = "",
    @SerialName("process")
    val process: String = "",
    @SerialName("uid")
    val uid: Long = 0L,
) {
    /** What the connection goes to: the host name when known, else the address. */
    val target: String get() = host.ifEmpty { sniffHost }.ifEmpty { destinationIp }
}
