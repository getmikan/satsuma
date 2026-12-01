package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone
import org.getmikan.satsuma.feature.profiles.R

/** The verdict of citrus -t under the editor, with its output when there is any. */
@Composable
internal fun CheckPanel(check: CheckResult) {
    Surface(color = MaterialTheme.colorScheme.surfaceContainerHigh, modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(12.dp)) {
            StatusChip(
                if (check.ok) stringResource(R.string.editor_check_ok, check.durationMs) else stringResource(R.string.editor_check_failed),
                if (check.ok) StatusTone.POSITIVE else StatusTone.NEGATIVE,
            )
            if (check.output.isNotBlank()) {
                SelectionContainer {
                    Text(
                        check.output,
                        style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle),
                        modifier = Modifier.heightIn(max = 180.dp).verticalScroll(rememberScrollState()).padding(top = 8.dp),
                    )
                }
            }
        }
    }
}
