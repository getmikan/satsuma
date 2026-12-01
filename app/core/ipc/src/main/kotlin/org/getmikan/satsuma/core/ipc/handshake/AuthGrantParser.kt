package org.getmikan.satsuma.core.ipc.handshake

import java.time.DateTimeException
import java.time.Instant
import kotlinx.serialization.json.Json
import org.getmikan.satsuma.core.model.AuthGrant

/** Reads the one JSON line satsumad auth-issue prints and checks it against the contract. */
internal object AuthGrantParser {
    private val TOKEN = Regex("^[A-Za-z0-9_-]{43}$")
    private val PORTS = 1..65_535
    private val APP_IDS = 10_000..99_999

    /** The grant of the first non-blank line of [stdout], or null when it is not a grant usable at [now]. */
    fun parse(json: Json, stdout: String, now: Instant): AuthGrant? {
        val line = stdout.lineSequence().map(String::trim).firstOrNull(String::isNotEmpty) ?: return null
        val grant = decode(json, line) ?: return null
        return grant.takeIf { it.isUsableAt(now) }
    }

    // The line carries the token, so a malformed one is reported as "no grant" and never echoed.
    private fun decode(json: Json, line: String): AuthGrant? = try {
        json.decodeFromString(AuthGrant.serializer(), line)
    } catch (e: IllegalArgumentException) {
        null
    } catch (e: DateTimeException) {
        null
    }

    private fun AuthGrant.isUsableAt(now: Instant): Boolean =
        port in PORTS && TOKEN.matches(token) && appId in APP_IDS && expiresAt.isAfter(now)
}
