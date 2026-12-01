package org.getmikan.satsuma.feature.apps

import android.graphics.Bitmap
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.data.apps.AppEntry
import org.getmikan.satsuma.core.ui.component.shimmer

private val ICON_SIZE = 40.dp

/** Icon, label and package of one app; the icon loads lazily and is cached by the repository. */
@Composable
internal fun AppListItem(row: AppRow, loadIcon: suspend (AppEntry, Int) -> Bitmap?, trailing: @Composable () -> Unit) {
    val sizePx = with(LocalDensity.current) { ICON_SIZE.roundToPx() }
    val icon by produceState<ImageBitmap?>(null, row.entry.packageName, row.entry.userId) {
        value = loadIcon(row.entry, sizePx)?.asImageBitmap()
    }
    ListItem(
        leadingContent = {
            val loaded = icon
            if (loaded != null) Image(loaded, contentDescription = null, modifier = Modifier.size(ICON_SIZE)) else Box(Modifier.size(ICON_SIZE).shimmer())
        },
        supportingContent = {
            Text(row.entry.packageName, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
        },
        trailingContent = trailing,
    ) {
        Text(row.entry.label, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}
