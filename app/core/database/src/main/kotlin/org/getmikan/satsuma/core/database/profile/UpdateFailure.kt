package org.getmikan.satsuma.core.database.profile

/** Why the last subscription update failed; the detail column carries the HTTP status or citrus -t output. */
enum class UpdateFailure {
    HTTP,
    TOO_LARGE,
    EMPTY,
    NETWORK,
    INVALID_PROFILE,

    /** The profile lists its rules in a form the overrides cannot be put in front of. */
    OVERRIDES,

    /** Any daemon failure while saving the downloaded profile. */
    DAEMON,
}
