package org.getmikan.satsuma.core.ui.format

import android.content.Context
import android.text.format.DateUtils
import android.text.format.Formatter
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.platform.LocalContext
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import org.getmikan.satsuma.core.ui.R

/** Numbers as people read them, in the app language. */
object Formats {
    fun bytes(context: Context, bytes: Long): String = Formatter.formatShortFileSize(context, bytes.coerceAtLeast(0L))

    fun speed(context: Context, bytesPerSecond: Long): String =
        context.getString(R.string.format_speed, bytes(context, bytesPerSecond))

    fun relativeTime(time: Instant, now: Instant): String =
        DateUtils.getRelativeTimeSpanString(time.toEpochMilli(), now.toEpochMilli(), DateUtils.MINUTE_IN_MILLIS).toString()

    fun date(time: Instant): String =
        DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM).withZone(ZoneId.systemDefault()).format(time)

    fun dateTime(time: Instant): String =
        DateTimeFormatter.ofLocalizedDateTime(FormatStyle.SHORT).withZone(ZoneId.systemDefault()).format(time)
}

@Composable
@ReadOnlyComposable
fun formatBytes(bytes: Long): String = Formats.bytes(LocalContext.current, bytes)

@Composable
@ReadOnlyComposable
fun formatSpeed(bytesPerSecond: Long): String = Formats.speed(LocalContext.current, bytesPerSecond)
