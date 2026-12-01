package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Error body of the controller. */
@Serializable
internal data class ControllerError(
    @SerialName("message")
    val message: String = "",
)
