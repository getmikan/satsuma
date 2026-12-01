package org.getmikan.satsuma.core.model.event

/** Event types of proto/satsuma/v1/ipc_schema.json (x-events), usable as GET /events?types=. */
object DaemonEventTypes {
    const val STATUS_CHANGED = "status.changed"
    const val SETTINGS_CHANGED = "settings.changed"
    const val NETWORK_CHANGED = "network.changed"
    const val GUARD_CHANGED = "guard.changed"
    const val PROFILES_CHANGED = "profiles.changed"
    const val LOG = "log"
    const val CITRUS = "citrus.event"
    const val CORE_UPDATE = "core.update"
    const val DROPPED = "dropped"

    val all: List<String> = listOf(
        STATUS_CHANGED, SETTINGS_CHANGED, NETWORK_CHANGED, GUARD_CHANGED, PROFILES_CHANGED,
        LOG, CITRUS, CORE_UPDATE, DROPPED,
    )
}
