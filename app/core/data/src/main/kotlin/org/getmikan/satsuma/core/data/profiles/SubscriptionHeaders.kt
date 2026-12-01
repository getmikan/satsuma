package org.getmikan.satsuma.core.data.profiles

import java.net.URLDecoder
import java.time.Instant

/** Parsers of the headers a subscription panel answers with. */
object SubscriptionHeaders {
    const val USER_INFO = "subscription-userinfo"
    const val UPDATE_INTERVAL = "profile-update-interval"
    const val CONTENT_DISPOSITION = "content-disposition"

    private const val UPLOAD = "upload"
    private const val DOWNLOAD = "download"
    private const val TOTAL = "total"
    private const val EXPIRE = "expire"
    private val TRAFFIC_KEYS = setOf(UPLOAD, DOWNLOAD, TOTAL)
    private val MAX_UPDATE_HOURS = 1..ProfileRepository.MAX_AUTO_UPDATE_HOURS
    private const val EXTENDED_FILENAME = "filename*="
    private const val PLAIN_FILENAME = "filename="
    private const val EXTENDED_VALUE_SEPARATOR = "''"
    private const val UTF_8 = "UTF-8"

    /** `upload=1; download=2; total=3; expire=1700000000`: keys in any case, numbers may be decimals. */
    fun quota(userInfo: String?): TrafficQuota? {
        if (userInfo.isNullOrBlank()) return null
        val values = userInfo.split(';').mapNotNull(::numberEntry).toMap()
        if (values.keys.none { it in TRAFFIC_KEYS }) return null
        return TrafficQuota(
            upload = values[UPLOAD] ?: 0L,
            download = values[DOWNLOAD] ?: 0L,
            total = values[TOTAL] ?: 0L,
            expireAt = values[EXPIRE]?.takeIf { it > 0 }?.let(Instant::ofEpochSecond),
        )
    }

    /** Hours between updates the panel suggests, when they are a sane number. */
    fun updateIntervalHours(value: String?): Int? = value?.trim()?.toIntOrNull()?.takeIf { it in MAX_UPDATE_HOURS }

    /** The file name of `attachment; filename*=UTF-8''...` (preferred) or `filename="..."`, without any path. */
    fun fileName(contentDisposition: String?): String? {
        val parameters = contentDisposition?.split(';')?.map(String::trim) ?: return null
        val extended = parameters.firstOrNull { it.startsWith(EXTENDED_FILENAME, ignoreCase = true) }?.let(::decodeExtended)
        val plain = parameters.firstOrNull { it.startsWith(PLAIN_FILENAME, ignoreCase = true) }
            ?.substring(PLAIN_FILENAME.length)?.trim()?.removeSurrounding("\"")
        val name = (extended ?: plain)?.substringAfterLast('/')?.substringAfterLast('\\')?.trim()
        return name?.takeIf(String::isNotEmpty)
    }

    private fun numberEntry(part: String): Pair<String, Long>? {
        val key = part.substringBefore('=', missingDelimiterValue = "").trim().lowercase()
        if (key.isEmpty()) return null
        val raw = part.substringAfter('=').trim()
        val number = raw.toLongOrNull() ?: raw.toDoubleOrNull()?.toLong() ?: return null
        return key to number.coerceAtLeast(0L)
    }

    // RFC 5987: charset''percent-encoded; a literal + must survive URLDecoder.
    private fun decodeExtended(parameter: String): String? {
        val value = parameter.substring(EXTENDED_FILENAME.length).trim().removeSurrounding("\"")
        val encoded = value.substringAfter(EXTENDED_VALUE_SEPARATOR, missingDelimiterValue = "")
        if (encoded.isEmpty()) return null
        return try {
            URLDecoder.decode(encoded.replace("+", "%2B"), UTF_8)
        } catch (e: IllegalArgumentException) {
            null
        }
    }
}
