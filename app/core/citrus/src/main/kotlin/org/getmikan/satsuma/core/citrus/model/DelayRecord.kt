package org.getmikan.satsuma.core.citrus.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** One delay test; [delay] is 0 when the test failed. */
@Serializable
data class DelayRecord(
    @SerialName("delay")
    val delay: Int = 0,
)
