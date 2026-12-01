package org.getmikan.satsuma.core.ui.notice

import androidx.annotation.StringRes
import org.getmikan.satsuma.core.common.error.AppError

/** A one-time message a screen shows in its snackbar. */
sealed interface Notice {
    data class Failure(val error: AppError) : Notice

    /** A plain message: a confirmation, or a refusal that needs no error details. */
    data class Done(@param:StringRes val message: Int) : Notice
}
