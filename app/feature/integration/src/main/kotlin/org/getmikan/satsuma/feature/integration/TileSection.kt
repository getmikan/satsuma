package org.getmikan.satsuma.feature.integration

import android.os.Build
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.feature.integration.tile.TileAddRequester
import org.getmikan.satsuma.feature.integration.tile.TileAddResult

internal fun LazyListScope.tileSection(onAddTile: (() -> Unit)?) {
    item(key = "tile_header") {
        SectionHeader(stringResource(R.string.integration_tile_title), summary = stringResource(R.string.integration_tile_hint))
    }
    item(key = "tile_action") {
        val inset = Modifier.padding(horizontal = BLOCK_INSET)
        if (onAddTile != null) {
            FilledTonalButton(onClick = onAddTile, modifier = inset) { Text(stringResource(R.string.integration_tile_add)) }
        } else {
            Text(stringResource(R.string.integration_tile_manual), modifier = inset, style = MaterialTheme.typography.bodyMedium)
        }
    }
}

/** The "Add tile" action on API 33+, null below: older releases only let the user add tiles. */
@Composable
internal fun rememberTileAddAction(onResult: (Int) -> Unit): (() -> Unit)? {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return null
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val currentOnResult by rememberUpdatedState(onResult)
    val requester = remember(context) { TileAddRequester(context.applicationContext) }
    return { scope.launch { currentOnResult(requester.request().message()) } }
}

private fun TileAddResult.message(): Int = when (this) {
    TileAddResult.ADDED -> R.string.integration_message_tile_added
    TileAddResult.ALREADY_ADDED -> R.string.integration_message_tile_already_added
    TileAddResult.NOT_ADDED -> R.string.integration_message_tile_not_added
    TileAddResult.FAILED -> R.string.integration_message_tile_add_failed
}
