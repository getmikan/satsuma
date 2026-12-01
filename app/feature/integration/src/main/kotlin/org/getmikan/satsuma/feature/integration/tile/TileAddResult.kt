package org.getmikan.satsuma.feature.integration.tile

import android.app.StatusBarManager
import android.os.Build
import androidx.annotation.RequiresApi

/** Outcome of asking the system to add the tile (API 33+). */
enum class TileAddResult {
    ADDED,
    ALREADY_ADDED,
    NOT_ADDED,
    FAILED,
    ;

    companion object {
        @RequiresApi(Build.VERSION_CODES.TIRAMISU)
        fun fromCode(code: Int): TileAddResult = when (code) {
            StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ADDED -> ADDED
            StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ALREADY_ADDED -> ALREADY_ADDED
            StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_NOT_ADDED -> NOT_ADDED
            // Negative codes: the request was refused (app in background, request already shown, ...).
            else -> FAILED
        }
    }
}
