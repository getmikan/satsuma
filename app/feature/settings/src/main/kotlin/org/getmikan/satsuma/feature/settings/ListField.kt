package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp

/** A list setting typed as text; saved only when every entry passes [parse]. */
@Composable
internal fun ListField(
    label: String,
    stored: List<String>,
    parse: (String) -> ListInput,
    onSave: (ListInput) -> Unit,
    enabled: Boolean = true,
) {
    var text by rememberSaveable { mutableStateOf(stored.joinToString("\n")) }
    LaunchedEffect(stored) { text = stored.joinToString("\n") }
    val input = parse(text)
    Column(Modifier.padding(horizontal = 16.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        OutlinedTextField(
            value = text,
            onValueChange = { text = it },
            label = { Text(label) },
            enabled = enabled,
            isError = !input.valid,
            supportingText = when {
                input.tooMany -> { { Text(stringResource(R.string.settings_list_too_long)) } }
                input.invalid.isNotEmpty() -> { { Text(stringResource(R.string.settings_list_invalid, input.invalid.joinToString())) } }
                else -> null
            },
            modifier = Modifier.fillMaxWidth(),
        )
        FilledTonalButton(onClick = { onSave(input) }, enabled = enabled && input.valid && input.values != stored) {
            Text(stringResource(R.string.settings_save))
        }
    }
}
