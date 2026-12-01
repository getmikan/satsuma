package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Body of POST /auth/ws-ticket: the exact path and query the socket will open. */
@Serializable
internal data class WsTicketRequest(
    @SerialName("path")
    val path: String,
)
