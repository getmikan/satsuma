package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** A message of the /connections stream; Go writes an empty connection list as null. */
@Serializable
data class ConnectionsSnapshot(
    @SerialName("downloadTotal")
    val downloadTotal: Long = 0L,
    @SerialName("uploadTotal")
    val uploadTotal: Long = 0L,
    @SerialName("connections")
    val connections: List<CitrusConnection>? = null,
) {
    val active: List<CitrusConnection> get() = connections.orEmpty()
}
