package org.getmikan.satsuma.feature.integration.control

/** What the Intent API does with one request. */
sealed interface ControlDecision {
    /** Nothing reaches the daemon and nothing is sent back to the caller. */
    data class Ignored(val reason: IgnoreReason) : ControlDecision

    /** An authenticated request: [code] and [data] become the ordered broadcast result. */
    data class Replied(val code: Int, val data: String) : ControlDecision
}
