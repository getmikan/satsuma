package org.getmikan.satsuma.feature.automation

import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardCapitalization
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.ui.R as UiR

/** Edits the label of a trusted network; an empty label shows the SSID instead. */
@Composable
internal fun LabelDialog(initialLabel: String, onConfirm: (String) -> Unit, onDismiss: () -> Unit) {
    var label by rememberSaveable { mutableStateOf(initialLabel) }
    val trimmed = label.trim()
    val fits = TrustedWifiValidator.labelFits(trimmed)
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.automation_rename)) },
        text = {
            OutlinedTextField(
                value = label,
                onValueChange = { label = it },
                label = { Text(stringResource(R.string.automation_label_field)) },
                singleLine = true,
                isError = !fits,
                supportingText = { Text("${trimmed.codePointCount(0, trimmed.length)}/${ContractPatterns.MAX_LABEL_LENGTH}") },
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
            )
        },
        confirmButton = {
            TextButton(onClick = { onConfirm(label) }, enabled = fits) { Text(stringResource(R.string.automation_save)) }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text(stringResource(UiR.string.action_cancel)) }
        },
    )
}
