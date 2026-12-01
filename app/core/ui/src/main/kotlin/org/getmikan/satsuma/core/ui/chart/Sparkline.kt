package org.getmikan.satsuma.core.ui.chart

import androidx.compose.foundation.Canvas
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics

/** One small series, scaled to its own maximum: memory, connection counts. */
@Composable
fun Sparkline(
    values: List<Long>,
    description: String,
    modifier: Modifier = Modifier,
    color: Color = MaterialTheme.colorScheme.secondary,
) {
    Canvas(modifier.semantics { contentDescription = description }) {
        drawArea(values, ceiling = maxOf(values.maxOrNull() ?: 0L, 1L), color = color)
    }
}
