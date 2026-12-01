package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Answer of POST /auth/ws-ticket: a one-time ticket for one WebSocket within [expiresIn] seconds. */
@Serializable
internal data class WsTicket(
    @SerialName("ticket")
    val ticket: String,
    @SerialName("expires_in")
    val expiresIn: Int = 0,
)
