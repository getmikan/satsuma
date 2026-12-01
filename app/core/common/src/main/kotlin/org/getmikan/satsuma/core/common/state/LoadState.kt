package org.getmikan.satsuma.core.common.state

import org.getmikan.satsuma.core.common.error.AppError

/** Something a screen loads: still on its way, there, or failed with a reason to show. */
sealed interface LoadState<out T> {
    data object Loading : LoadState<Nothing>

    data class Ready<T>(val value: T) : LoadState<T>

    data class Failed(val error: AppError) : LoadState<Nothing>
}
