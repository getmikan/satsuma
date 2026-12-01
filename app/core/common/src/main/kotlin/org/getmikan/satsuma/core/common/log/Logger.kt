package org.getmikan.satsuma.core.common.log

/**
 * Diagnostics sink; the app binds it to logcat. Callers pass only safe text: never the daemon
 * token, the Citrus secret, subscription URLs, profile content or the age key.
 */
interface Logger {
    fun info(tag: String, message: String)

    fun warn(tag: String, message: String)
}
