// Highlighting needs the TextFieldValue text field: see YamlVisualTransformation.
@file:Suppress("DEPRECATION")

package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.CodeTextStyle

/** Highlighting re-runs on every keystroke; above this size typing stays fast without it. */
private const val MAX_HIGHLIGHTED_CHARS = 256 * 1024

/**
 * A monospace editor without line wrapping: line numbers and text scroll together, so number n
 * always sits next to line n. [revealOffset] scrolls a search hit into view.
 */
@Composable
internal fun CodeEditor(value: TextFieldValue, onValueChange: (TextFieldValue) -> Unit, revealOffset: Int?, modifier: Modifier = Modifier) {
    val vertical = rememberScrollState()
    var layout by remember { mutableStateOf<TextLayoutResult?>(null) }
    val style = MaterialTheme.typography.bodySmall.merge(CodeTextStyle).copy(color = MaterialTheme.colorScheme.onSurface)
    val lineCount = remember(value.text) { value.text.count { it == '\n' } + 1 }
    val numbers = remember(lineCount) { (1..lineCount).joinToString("\n") }
    val colors = MaterialTheme.colorScheme
    val highlighting = remember(colors.primary, colors.tertiary, colors.outline) { YamlVisualTransformation(colors.primary, colors.tertiary, colors.outline) }
    LaunchedEffect(revealOffset) {
        val result = layout ?: return@LaunchedEffect
        val offset = revealOffset?.coerceIn(0, value.text.length) ?: return@LaunchedEffect
        vertical.animateScrollTo(result.getLineTop(result.getLineForOffset(offset)).toInt())
    }
    Row(modifier.verticalScroll(vertical)) {
        Text(numbers, style = style.copy(color = colors.outline, textAlign = TextAlign.End), modifier = Modifier.padding(horizontal = 8.dp))
        Box(Modifier.horizontalScroll(rememberScrollState())) {
            BasicTextField(
                value = value,
                onValueChange = onValueChange,
                textStyle = style,
                visualTransformation = if (value.text.length <= MAX_HIGHLIGHTED_CHARS) highlighting else VisualTransformation.None,
                cursorBrush = SolidColor(colors.primary),
                onTextLayout = { layout = it },
                modifier = Modifier.padding(end = 24.dp),
            )
        }
    }
}
