package org.getmikan.satsuma.core.ui.chart

import androidx.compose.foundation.Canvas
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics

/**
 * Upload and download over time as two filled areas on one scale; [description] is what a screen
 * reader says instead of the picture.
 */
@Composable
fun TrafficChart(
    upload: List<Long>,
    download: List<Long>,
    description: String,
    modifier: Modifier = Modifier,
    uploadColor: Color = MaterialTheme.colorScheme.tertiary,
    downloadColor: Color = MaterialTheme.colorScheme.primary,
    gridColor: Color = MaterialTheme.colorScheme.outlineVariant,
) {
    Canvas(modifier.semantics { contentDescription = description }) {
        val ceiling = maxOf(upload.maxOrNull() ?: 0L, download.maxOrNull() ?: 0L, 1L)
        drawGrid(gridColor)
        drawArea(download, ceiling, downloadColor)
        drawArea(upload, ceiling, uploadColor)
    }
}

private const val GRID_LINES = 3
private const val GRID_STROKE = 1f

private fun DrawScope.drawGrid(color: Color) {
    for (line in 1..GRID_LINES) {
        val y = size.height * line / (GRID_LINES + 1)
        drawLine(color, start = Offset(0f, y), end = Offset(size.width, y), strokeWidth = GRID_STROKE)
    }
}
