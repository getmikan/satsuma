package org.getmikan.satsuma.feature.integration.control

/** Commands of the Intent API; [wireName] is the value of the `command` extra. */
enum class ControlCommand(val wireName: String) {
    START("start"),
    STOP("stop"),
    TOGGLE("toggle"),
    RESTART("restart"),
    ACTIVATE_PROFILE("activate_profile"),
    ;

    companion object {
        /** Exact match only: a near miss such as "Start" is refused rather than guessed. */
        fun fromWireName(name: String?): ControlCommand? = entries.firstOrNull { it.wireName == name }
    }
}
