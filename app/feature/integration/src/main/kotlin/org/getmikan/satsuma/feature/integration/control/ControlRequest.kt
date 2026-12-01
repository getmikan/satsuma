package org.getmikan.satsuma.feature.integration.control

import android.content.Intent
import org.getmikan.satsuma.core.common.log.Logger

/** Extras of one Intent API broadcast, read once at the boundary; nothing here is trusted yet. */
class ControlRequest(
    val command: String?,
    val profileId: String?,
    val secret: String?,
) {
    // The secret must never reach a log line or a crash report through toString().
    override fun toString(): String = "ControlRequest(command=$command, profileId=$profileId)"

    companion object {
        private const val TAG = "Control"

        /** Returns null when the extras cannot be read at all. */
        fun from(intent: Intent, logger: Logger): ControlRequest? = try {
            ControlRequest(
                command = intent.getStringExtra(ControlContract.EXTRA_COMMAND),
                profileId = intent.getStringExtra(ControlContract.EXTRA_PROFILE_ID),
                secret = intent.getStringExtra(ControlContract.EXTRA_SECRET),
            )
        } catch (e: RuntimeException) {
            // Any app may send this broadcast. On API 31-32 reading one extra unparcels the whole
            // Bundle, so a crafted Parcelable or Serializable value throws here (BadParcelableException
            // or a bare RuntimeException); the request is refused instead of crashing the app.
            logger.warn(TAG, "unreadable extras (${e.javaClass.simpleName})")
            null
        }
    }
}
