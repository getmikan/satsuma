package org.getmikan.satsuma.core.model

/** Patterns and limits of proto/satsuma/v1/ipc_schema.json for client-side validation. */
object ContractPatterns {
    val PACKAGE_NAME = Regex("^[A-Za-z][A-Za-z0-9_]*(\\.[A-Za-z0-9_]+)+$")
    val PROFILE_ID = Regex("^[a-z0-9-]{1,64}$")
    val BSSID = Regex("^([0-9a-f]{2}:){5}[0-9a-f]{2}$")
    val INTERFACE_PATTERN = Regex("^[A-Za-z0-9_.:-]{1,15}\\*?$")
    val DOMAIN = Regex("^([A-Za-z0-9-]{1,63}\\.)*[A-Za-z0-9-]{1,63}$")
    val AGE_SECRET_KEY = Regex("^AGE-SECRET-KEY-1[0-9A-Z]{58}$")

    const val MAX_USER_ID = 999
    const val MAX_SSID_BYTES = 32
    const val MAX_LABEL_LENGTH = 64
    const val MAX_DOMAIN_LENGTH = 253
    const val MAX_TRUSTED_WIFI = 64
    const val MAX_PROFILE_NAME_LENGTH = 128
    const val MAX_PROFILE_BYTES = 8 * 1024 * 1024
    const val MAX_LOGS_TAIL = 1000

    /** Lower-cases and validates a BSSID as the daemon expects it, or returns null. */
    fun normalizeBssid(raw: String): String? = raw.trim().lowercase().takeIf { BSSID.matches(it) }
}
