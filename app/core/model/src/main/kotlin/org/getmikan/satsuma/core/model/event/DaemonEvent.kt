package org.getmikan.satsuma.core.model.event

import java.time.Instant
import kotlinx.serialization.json.Json
import org.getmikan.satsuma.core.model.CoreUpdateProgress
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.Dropped
import org.getmikan.satsuma.core.model.GuardStatus
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.ProfileInfo
import org.getmikan.satsuma.core.model.ProfileList
import org.getmikan.satsuma.core.model.Settings

/** A decoded daemon event. Types the app does not know arrive as [Unknown]. */
sealed interface DaemonEvent {
    val time: Instant

    data class StatusChanged(override val time: Instant, val status: DaemonStatus) : DaemonEvent

    data class SettingsChanged(override val time: Instant, val settings: Settings) : DaemonEvent

    data class NetworkChanged(override val time: Instant, val snapshot: NetworkSnapshot) : DaemonEvent

    data class GuardChanged(override val time: Instant, val guard: GuardStatus) : DaemonEvent

    data class ProfilesChanged(override val time: Instant, val profiles: List<ProfileInfo>) : DaemonEvent

    data class Log(override val time: Instant, val line: LogLine) : DaemonEvent

    data class Citrus(override val time: Instant, val event: CitrusEvent) : DaemonEvent

    data class CoreUpdate(override val time: Instant, val progress: CoreUpdateProgress) : DaemonEvent

    /** The daemon dropped [count] events because this subscriber read too slowly. */
    data class EventsDropped(override val time: Instant, val count: Long) : DaemonEvent

    data class Unknown(override val time: Instant, val type: String) : DaemonEvent

    companion object {
        /** Decodes the payload of [envelope] by its type. */
        fun decode(json: Json, envelope: DaemonEventEnvelope): DaemonEvent {
            val time = envelope.time
            val data = envelope.data
            return when (envelope.type) {
                DaemonEventTypes.STATUS_CHANGED -> StatusChanged(time, json.decodeFromJsonElement(DaemonStatus.serializer(), data))
                DaemonEventTypes.SETTINGS_CHANGED -> SettingsChanged(time, json.decodeFromJsonElement(Settings.serializer(), data))
                DaemonEventTypes.NETWORK_CHANGED -> NetworkChanged(time, json.decodeFromJsonElement(NetworkSnapshot.serializer(), data))
                DaemonEventTypes.GUARD_CHANGED -> GuardChanged(time, json.decodeFromJsonElement(GuardStatus.serializer(), data))
                DaemonEventTypes.PROFILES_CHANGED ->
                    ProfilesChanged(time, json.decodeFromJsonElement(ProfileList.serializer(), data).profiles)
                DaemonEventTypes.LOG -> Log(time, json.decodeFromJsonElement(LogLine.serializer(), data))
                DaemonEventTypes.CITRUS -> Citrus(time, json.decodeFromJsonElement(CitrusEvent.serializer(), data))
                DaemonEventTypes.CORE_UPDATE -> CoreUpdate(time, json.decodeFromJsonElement(CoreUpdateProgress.serializer(), data))
                DaemonEventTypes.DROPPED -> EventsDropped(time, json.decodeFromJsonElement(Dropped.serializer(), data).count)
                else -> Unknown(time, envelope.type)
            }
        }

        /** Decodes one text message of GET /events. */
        fun decode(json: Json, text: String): DaemonEvent =
            decode(json, json.decodeFromString(DaemonEventEnvelope.serializer(), text))
    }
}
