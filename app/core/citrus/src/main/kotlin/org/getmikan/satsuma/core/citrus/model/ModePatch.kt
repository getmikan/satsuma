package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Body of PATCH /configs that switches the tunnel mode. */
@Serializable
internal data class ModePatch(
    @SerialName("mode")
    val mode: CitrusMode,
)
