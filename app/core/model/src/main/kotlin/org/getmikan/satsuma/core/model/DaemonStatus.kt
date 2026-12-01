package org.getmikan.satsuma.core.model

import java.time.Instant
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.getmikan.satsuma.core.model.serialization.InstantSerializer

/** Result of daemon.status and proxy.*, payload of status.changed. */
@Serializable
data class DaemonStatus(
    @SerialName("state")
    val state: DaemonState = DaemonState.STOPPED,
    @SerialName("state_since")
    @Serializable(with = InstantSerializer::class)
    val stateSince: Instant = Instant.EPOCH,
    @SerialName("mode")
    val mode: ProxyMode = ProxyMode.TPROXY,
    @SerialName("effective_mode")
    val effectiveMode: ProxyMode? = null,
    @SerialName("reason")
    val reason: String = "",
    @SerialName("daemon")
    val daemon: DaemonInfo = DaemonInfo(),
    @SerialName("citrus")
    val citrus: CitrusInfo = CitrusInfo(),
    @SerialName("engine")
    val engine: EngineInfo = EngineInfo(),
    @SerialName("guard")
    val guard: GuardStatus = GuardStatus(),
    @SerialName("network")
    val network: NetworkSummary = NetworkSummary(),
    @SerialName("active_profile")
    val activeProfile: ProfileRef? = null,
)
