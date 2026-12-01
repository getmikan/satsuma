package org.getmikan.satsuma.feature.integration

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.CodeTextStyle

private val CODE_PADDING = 12.dp
private val LINE_SPACING = 4.dp

/** Selectable monospace text on a tonal surface, for commands users copy into other apps. */
@Composable
internal fun CodeBlock(lines: List<String>) {
    Surface(color = MaterialTheme.colorScheme.surfaceContainerHigh, shape = MaterialTheme.shapes.medium) {
        SelectionContainer {
            Column(Modifier.fillMaxWidth().padding(CODE_PADDING), verticalArrangement = Arrangement.spacedBy(LINE_SPACING)) {
                lines.forEach { Text(it, style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle)) }
            }
        }
    }
}
