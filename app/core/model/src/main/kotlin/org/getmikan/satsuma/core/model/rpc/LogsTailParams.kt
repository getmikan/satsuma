package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.LogSource

@Serializable
data class LogsTailParams(
    @SerialName("source")
    val source: LogSource = LogSource.DAEMON,
    @SerialName("limit")
    val limit: Int = 200,
)
