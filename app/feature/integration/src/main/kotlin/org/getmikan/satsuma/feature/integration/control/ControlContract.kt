package org.getmikan.satsuma.feature.integration.control

/**
 * The public surface of the Intent API that Tasker, MacroDroid and adb talk to.
 * Changing a value here breaks every automation users have already set up.
 */
object ControlContract {
    const val ACTION = "org.getmikan.satsuma.action.CONTROL"

    const val EXTRA_COMMAND = "command"
    const val EXTRA_PROFILE_ID = "profile_id"
    const val EXTRA_SECRET = "secret"

    /*
     * Result codes of an ordered broadcast (adb am broadcast prints them). A rejected caller
     * (API off, wrong secret) gets no result at all, so it cannot tell Satsuma apart from an app
     * that is not installed.
     */
    const val RESULT_OK = 1
    const val RESULT_BAD_REQUEST = 2
    const val RESULT_DAEMON_ERROR = 3
    const val RESULT_UNAVAILABLE = 4
    const val RESULT_TIMEOUT = 5

    /** Not set by Satsuma: what the caller sees when its request was ignored (adb sends 0). */
    const val RESULT_NONE = 0

    /** Result data for [RESULT_BAD_REQUEST]. */
    const val DATA_BAD_COMMAND = "bad_command"
    const val DATA_BAD_PROFILE_ID = "bad_profile_id"
}
