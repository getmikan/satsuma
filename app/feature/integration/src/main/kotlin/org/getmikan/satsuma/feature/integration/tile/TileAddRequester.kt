package org.getmikan.satsuma.feature.integration.tile

import android.app.StatusBarManager
import android.content.ComponentName
import android.content.Context
import android.graphics.drawable.Icon
import android.os.Build
import androidx.annotation.RequiresApi
import kotlin.coroutines.resume
import kotlinx.coroutines.suspendCancellableCoroutine
import org.getmikan.satsuma.feature.integration.R

/** Asks System UI to add the Satsuma tile; the app must be in the foreground when calling. */
@RequiresApi(Build.VERSION_CODES.TIRAMISU)
internal class TileAddRequester(private val context: Context) {
    suspend fun request(): TileAddResult = suspendCancellableCoroutine { continuation ->
        val statusBar = context.getSystemService(StatusBarManager::class.java)
        if (statusBar == null) {
            continuation.resume(TileAddResult.FAILED)
            return@suspendCancellableCoroutine
        }
        statusBar.requestAddTileService(
            ComponentName(context, SatsumaTileService::class.java),
            context.getString(R.string.integration_tile_label),
            Icon.createWithResource(context, R.drawable.integration_tile_icon),
            context.mainExecutor,
        ) { code -> continuation.resume(TileAddResult.fromCode(code)) }
    }
}
