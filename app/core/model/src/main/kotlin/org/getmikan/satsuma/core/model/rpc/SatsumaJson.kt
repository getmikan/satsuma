package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.json.Json

/** JSON settings of the IPC contract. */
object SatsumaJson {
    /**
     * For talking to the daemon: unknown fields and enum values from a newer daemon are ignored
     * (they fall back to the property default), nulls of optional objects are written explicitly.
     */
    val default: Json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        explicitNulls = true
        encodeDefaults = true
    }

    /** For contract tests: any unknown field or value is an error. */
    val strict: Json = Json {
        ignoreUnknownKeys = false
        coerceInputValues = false
        explicitNulls = true
        encodeDefaults = true
    }
}
