package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Citrus controller access. Keep in memory only; WebSockets use POST /auth/ws-ticket. */
@Serializable
data class CitrusCredentials(
    @SerialName("controller_url")
    val controllerUrl: String = "",
    @SerialName("secret")
    val secret: String = "",
    @SerialName("ui_url")
    val uiUrl: String = "",
) {
    override fun toString(): String =
        "CitrusCredentials(controllerUrl=$controllerUrl, secret=${Redaction.SECRET}, uiUrl=$uiUrl)"
}
