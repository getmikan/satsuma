package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Box
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ListItem
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue

/** A setting with one of a few values, picked from a menu at the end of the row. */
@Composable
internal fun <T> ChoiceRow(
    title: String,
    options: List<T>,
    selected: T,
    label: @Composable (T) -> String,
    onSelect: (T) -> Unit,
    summary: String? = null,
    enabled: Boolean = true,
) {
    var open by remember { mutableStateOf(false) }
    ListItem(
        enabled = enabled,
        supportingContent = summary?.let { { Text(it) } },
        trailingContent = {
            Box {
                TextButton(onClick = { open = true }, enabled = enabled) { Text(label(selected)) }
                DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
                    options.forEach { option ->
                        DropdownMenuItem(
                            text = { Text(label(option)) },
                            leadingIcon = { RadioButton(selected = option == selected, onClick = null) },
                            onClick = {
                                open = false
                                onSelect(option)
                            },
                        )
                    }
                }
            }
        },
    ) {
        Text(title)
    }
}
