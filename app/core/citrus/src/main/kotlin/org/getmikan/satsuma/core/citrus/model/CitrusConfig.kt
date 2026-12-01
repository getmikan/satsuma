package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The part of GET /configs the app shows. */
@Serializable
data class CitrusConfig(
    @SerialName("mode")
    val mode: CitrusMode = CitrusMode.RULE,
)
