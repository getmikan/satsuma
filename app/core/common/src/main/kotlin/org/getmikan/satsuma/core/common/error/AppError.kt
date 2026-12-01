package org.getmikan.satsuma.core.common.error

import org.getmikan.satsuma.core.model.api.DaemonConnectionState

/** A failure the user can understand and act on; the UI maps every case to a localized message. */
sealed interface AppError {
    /** No root, no module, the daemon is down or the handshake failed. */
    data class Unavailable(val state: DaemonConnectionState) : AppError

    /** satsumad did not answer or answered something unreadable. */
    data object DaemonUnreachable : AppError

    /** Another state transition is running in the daemon. */
    data object Busy : AppError

    /** The settings kept changing elsewhere while they were being saved. */
    data object Conflict : AppError

    /** The request does not fit the daemon state, for example start without an active profile. */
    data class InvalidState(val reason: String) : AppError

    /** The daemon refused a value; [reason] names the field. */
    data class InvalidParams(val reason: String) : AppError

    /** citrus -t rejected a profile; [output] is its redacted output. */
    data class ConfigInvalid(val output: String) : AppError

    data object NotFound : AppError

    /** A kernel capability is missing; [reason] names it. */
    data class Unsupported(val reason: String) : AppError

    /** The daemon could not reach the Citrus core. */
    data object CitrusUnavailable : AppError

    /** Any other daemon error. */
    data class Daemon(val code: Int, val message: String) : AppError

    /** The Citrus controller answered with an error. */
    data class Citrus(val status: Int, val message: String) : AppError

    /** The Citrus controller did not answer or answered something unreadable. */
    data object CitrusUnreachable : AppError

    /** The subscription server answered with HTTP [status]. */
    data class DownloadHttp(val status: Int) : AppError

    /** A profile, downloaded or edited, is larger than the daemon accepts (8 MiB). */
    data object ProfileTooLarge : AppError

    data object DownloadEmpty : AppError

    /** The subscription could not be downloaded: network, TLS or timeout. */
    data object DownloadFailed : AppError

    /** The profile lists its rules in a form the user rules cannot be put in front of. */
    data object OverridesUnsupported : AppError

    data object FileTooLarge : AppError

    data object FileUnreadable : AppError
}
