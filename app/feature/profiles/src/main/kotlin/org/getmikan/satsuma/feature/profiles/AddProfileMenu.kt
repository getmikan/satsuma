package org.getmikan.satsuma.feature.profiles

import androidx.compose.foundation.layout.Box
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.CloudDownload
import androidx.compose.material.icons.outlined.EditNote
import androidx.compose.material.icons.outlined.FileOpen
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.LoadingIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.layout.size

/** The add button: a subscription by URL, a file, or an empty profile in the editor. */
@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
internal fun AddProfileMenu(busy: Boolean, onAddSubscription: () -> Unit, onImport: () -> Unit, onCreate: () -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        ExtendedFloatingActionButton(
            onClick = { if (!busy) open = true },
            icon = { if (busy) LoadingIndicator(Modifier.size(24.dp)) else Icon(Icons.Outlined.Add, contentDescription = null) },
            text = { Text(stringResource(if (busy) R.string.profiles_adding else R.string.profiles_add)) },
        )
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            MenuEntry(Icons.Outlined.CloudDownload, stringResource(R.string.profiles_add_subscription)) {
                open = false
                onAddSubscription()
            }
            MenuEntry(Icons.Outlined.FileOpen, stringResource(R.string.profiles_import_file)) {
                open = false
                onImport()
            }
            MenuEntry(Icons.Outlined.EditNote, stringResource(R.string.profiles_create)) {
                open = false
                onCreate()
            }
        }
    }
}

@Composable
private fun MenuEntry(icon: ImageVector, label: String, onClick: () -> Unit) {
    DropdownMenuItem(text = { Text(label) }, leadingIcon = { Icon(icon, contentDescription = null) }, onClick = onClick)
}
