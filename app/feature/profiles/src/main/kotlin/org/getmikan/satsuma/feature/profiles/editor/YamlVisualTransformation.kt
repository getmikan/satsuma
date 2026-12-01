// VisualTransformation is deprecated, but the state-based text field has no public way to style
// spans yet (OutputTransformation can only change the text): it is still the highlighting hook.
@file:Suppress("DEPRECATION")

package org.getmikan.satsuma.feature.profiles.editor

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation

/** Paints [YamlHighlighter] spans; the text itself is not changed, so offsets map one to one. */
internal class YamlVisualTransformation(
    private val keyColor: Color,
    private val stringColor: Color,
    private val commentColor: Color,
) : VisualTransformation {
    override fun filter(text: AnnotatedString): TransformedText {
        val styled = AnnotatedString.Builder(text).apply {
            YamlHighlighter.spans(text.text).forEach { span -> addStyle(SpanStyle(color = colorOf(span.kind)), span.start, span.end) }
        }.toAnnotatedString()
        return TransformedText(styled, OffsetMapping.Identity)
    }

    private fun colorOf(kind: HighlightKind): Color = when (kind) {
        HighlightKind.KEY -> keyColor
        HighlightKind.STRING -> stringColor
        HighlightKind.COMMENT -> commentColor
    }

    // Equality lets the text field skip re-highlighting when only the colors object is recreated.
    override fun equals(other: Any?): Boolean =
        other is YamlVisualTransformation && other.keyColor == keyColor && other.stringColor == stringColor && other.commentColor == commentColor

    override fun hashCode(): Int = (keyColor.hashCode() * HASH_PRIME + stringColor.hashCode()) * HASH_PRIME + commentColor.hashCode()

    private companion object {
        const val HASH_PRIME = 31
    }
}
