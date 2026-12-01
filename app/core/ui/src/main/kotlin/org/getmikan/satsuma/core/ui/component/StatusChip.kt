package org.getmikan.satsuma.core.ui.component

import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

/** A compact state label; the tone picks its colors from the scheme so it follows dynamic color. */
@Composable
fun StatusChip(text: String, tone: StatusTone, modifier: Modifier = Modifier) {
    val (container, content) = toneColors(tone)
    Surface(color = container, contentColor = content, shape = MaterialTheme.shapes.small, modifier = modifier) {
        Text(text, style = MaterialTheme.typography.labelMedium, modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp))
    }
}

@Composable
private fun toneColors(tone: StatusTone): Pair<Color, Color> {
    val colors = MaterialTheme.colorScheme
    return when (tone) {
        StatusTone.POSITIVE -> colors.primaryContainer to colors.onPrimaryContainer
        StatusTone.NEUTRAL -> colors.surfaceContainerHighest to colors.onSurfaceVariant
        StatusTone.WARNING -> colors.tertiaryContainer to colors.onTertiaryContainer
        StatusTone.NEGATIVE -> colors.errorContainer to colors.onErrorContainer
    }
}
