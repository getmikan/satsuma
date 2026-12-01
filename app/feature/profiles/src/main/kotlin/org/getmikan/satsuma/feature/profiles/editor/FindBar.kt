package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.KeyboardArrowDown
import androidx.compose.material.icons.outlined.KeyboardArrowUp
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.feature.profiles.R

/** Query, the position among the hits and buttons to step through them. */
@Composable
internal fun FindBar(query: String, onQueryChange: (String) -> Unit, current: Int, total: Int, onPrevious: () -> Unit, onNext: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
        OutlinedTextField(
            value = query,
            onValueChange = onQueryChange,
            singleLine = true,
            label = { Text(stringResource(R.string.editor_find)) },
            modifier = Modifier.weight(1f),
        )
        Text(
            if (total == 0) stringResource(R.string.editor_find_none) else stringResource(R.string.editor_find_position, current + 1, total),
            style = MaterialTheme.typography.labelMedium,
            modifier = Modifier.padding(horizontal = 8.dp),
        )
        IconButton(onClick = onPrevious, enabled = total > 0) { Icon(Icons.Outlined.KeyboardArrowUp, stringResource(R.string.editor_find_previous)) }
        IconButton(onClick = onNext, enabled = total > 0) { Icon(Icons.Outlined.KeyboardArrowDown, stringResource(R.string.editor_find_next)) }
    }
}
