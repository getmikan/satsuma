package org.getmikan.satsuma.feature.profiles

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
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
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.SecureWindowWhile
import org.getmikan.satsuma.core.ui.R as UiR

/**
 * URL, optional name and update interval of a new subscription. The URL is never prefilled from the
 * clipboard, and its panel token stays out of screenshots while the dialog is open.
 */
@Composable
internal fun AddSubscriptionDialog(
    isValidUrl: (String) -> Boolean,
    onAdd: (url: String, name: String, choice: AutoUpdateChoice) -> Unit,
    onDismiss: () -> Unit,
) {
    var url by rememberSaveable { mutableStateOf("") }
    var name by rememberSaveable { mutableStateOf("") }
    var choice by rememberSaveable { mutableStateOf(AutoUpdateChoice.FROM_PANEL) }
    val urlValid = isValidUrl(url)
    SecureWindowWhile(true)
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.profiles_add_subscription)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                OutlinedTextField(
                    value = url,
                    onValueChange = { url = it },
                    label = { Text(stringResource(R.string.profiles_url)) },
                    isError = url.isNotBlank() && !urlValid,
                    supportingText = { Text(stringResource(R.string.profiles_url_hint)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false),
                )
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text(stringResource(R.string.profiles_name_optional)) },
                    singleLine = true,
                )
                IntervalPicker(choice, AutoUpdateChoice.entries, onChoose = { choice = it })
            }
        },
        confirmButton = { TextButton(onClick = { onAdd(url.trim(), name.trim(), choice) }, enabled = urlValid) { Text(stringResource(R.string.profiles_add)) } },
        dismissButton = { TextButton(onClick = onDismiss) { Text(stringResource(UiR.string.action_cancel)) } },
    )
}
