package org.getmikan.satsuma.core.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Lifecycle state of the proxy in the daemon. */
@Serializable
enum class DaemonState {
    @SerialName("stopped")
    STOPPED,
    @SerialName("starting")
    STARTING,
    @SerialName("running")
    RUNNING,
    @SerialName("restarting")
    RESTARTING,
    @SerialName("paused")
    PAUSED,
    @SerialName("failsafe")
    FAILSAFE,
    @SerialName("stopping")
    STOPPING,
}
