package org.getmikan.satsuma.feature.integration.control

/** Why a request was dropped before authentication succeeded; only ever logged. */
enum class IgnoreReason {
    DISABLED,
    MALFORMED,
    UNAUTHORIZED,
}
