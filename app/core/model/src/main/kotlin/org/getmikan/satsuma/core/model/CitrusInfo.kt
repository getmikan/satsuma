package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class CitrusInfo(
    @SerialName("running")
    val running: Boolean = false,
    @SerialName("ready")
    val ready: Boolean = false,
    @SerialName("pid")
    val pid: Int = 0,
    @SerialName("version")
    val version: String = "",
    @SerialName("core")
    val core: String = "",
    @SerialName("restarts")
    val restarts: Int = 0,
    @SerialName("last_exit")
    val lastExit: String = "",
    @SerialName("controller_addr")
    val controllerAddr: String = "",
)
