package org.getmikan.satsuma.core.data.profiles

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

/**
 * Subscription URLs carry the panel token: they are validated here and shown only as their host.
 * Only https leaves the device; the network security config allows cleartext to loopback alone.
 */
object SubscriptionUrls {
    private const val HTTPS = "https"
    private val LOOPBACK_HOSTS = setOf("127.0.0.1", "localhost", "::1")

    fun parse(raw: String): HttpUrl? = raw.trim().toHttpUrlOrNull()?.takeIf { it.host.isNotEmpty() && (it.scheme == HTTPS || it.host in LOOPBACK_HOSTS) }

    fun isValid(raw: String): Boolean = parse(raw) != null

    /** What the UI shows instead of the URL. */
    fun hostOf(raw: String): String = parse(raw)?.host.orEmpty()
}
