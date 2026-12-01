package org.getmikan.satsuma.core.citrus

import java.io.IOException

/** Failures of [CitrusApiClient] calls. Daemon failures while fetching credentials stay SatsumaException. */
sealed class CitrusApiException(message: String, cause: Throwable? = null) : Exception(message, cause) {
    /** The controller answered [status]; [serverMessage] is its own (English) text. */
    class Http(val status: Int, val serverMessage: String) : CitrusApiException("Citrus answered $status: $serverMessage")

    /** The controller did not answer: Citrus is starting, restarting or stopped. */
    class Unreachable(cause: IOException) : CitrusApiException("Citrus controller unreachable", cause)

    /** The answer could not be decoded; the payload is not quoted, it may hold secrets. */
    class Malformed(what: String) : CitrusApiException("malformed $what")

    /** satsumad handed out a controller that is not plain HTTP on loopback, or no secret. */
    class InvalidController : CitrusApiException("the controller must be http on loopback with a secret")
}
