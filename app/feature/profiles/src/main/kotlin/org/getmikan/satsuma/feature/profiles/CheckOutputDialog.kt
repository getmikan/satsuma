package org.getmikan.satsuma.feature.profiles

import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.ui.component.CodeTextStyle

/** citrus -t output of a refused profile, selectable for copying by hand. */
@Composable
internal fun CheckOutputDialog(output: String, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.profiles_check_failed)) },
        text = {
            SelectionContainer {
                Text(output, style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle), modifier = Modifier.verticalScroll(rememberScrollState()))
            }
        },
        confirmButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.profiles_close)) } },
    )
}
