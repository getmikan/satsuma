package org.getmikan.satsuma.core.model

/** What toString() prints instead of a secret, so string templates cannot leak one. */
internal object Redaction {
    const val SECRET = "<redacted>"

    /** Profile content can hold server passwords: only its size is printed. */
    fun content(value: String): String = "<${value.length} chars>"
}
