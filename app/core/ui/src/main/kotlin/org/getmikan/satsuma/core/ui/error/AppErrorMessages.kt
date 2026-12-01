package org.getmikan.satsuma.core.ui.error

import android.content.res.Resources
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.platform.LocalResources
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.ui.R

/** One localized sentence per [AppError]; long details (citrus -t output) are shown apart from it. */
fun AppError.message(resources: Resources): String = when (this) {
    is AppError.Unavailable -> resources.getString(R.string.error_unavailable)
    AppError.DaemonUnreachable -> resources.getString(R.string.error_daemon_unreachable)
    AppError.Busy -> resources.getString(R.string.error_busy)
    AppError.Conflict -> resources.getString(R.string.error_conflict)
    is AppError.InvalidState -> resources.getString(R.string.error_invalid_state, reason)
    is AppError.InvalidParams -> resources.getString(R.string.error_invalid_params, reason)
    is AppError.ConfigInvalid -> resources.getString(R.string.error_config_invalid)
    AppError.NotFound -> resources.getString(R.string.error_not_found)
    is AppError.Unsupported -> resources.getString(R.string.error_unsupported, reason)
    AppError.CitrusUnavailable -> resources.getString(R.string.error_citrus_unavailable)
    is AppError.Daemon -> resources.getString(R.string.error_daemon, code, message)
    is AppError.Citrus -> resources.getString(R.string.error_citrus, status, message)
    AppError.CitrusUnreachable -> resources.getString(R.string.error_citrus_unreachable)
    is AppError.DownloadHttp -> resources.getString(R.string.error_download_http, status)
    AppError.ProfileTooLarge -> resources.getString(R.string.error_profile_too_large)
    AppError.DownloadEmpty -> resources.getString(R.string.error_download_empty)
    AppError.DownloadFailed -> resources.getString(R.string.error_download_failed)
    AppError.OverridesUnsupported -> resources.getString(R.string.error_overrides_unsupported)
    AppError.FileTooLarge -> resources.getString(R.string.error_file_too_large)
    AppError.FileUnreadable -> resources.getString(R.string.error_file_unreadable)
}

@Composable
@ReadOnlyComposable
fun AppError.message(): String = message(LocalResources.current)
