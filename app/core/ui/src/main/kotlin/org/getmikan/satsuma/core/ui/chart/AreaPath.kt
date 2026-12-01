package org.getmikan.satsuma.core.ui.chart

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke

private const val FILL_ALPHA = 0.28f
private const val LINE_WIDTH_DP = 2f

/** Draws [values] (newest last) as a line with a fading fill, scaled so [ceiling] touches the top. */
internal fun DrawScope.drawArea(values: List<Long>, ceiling: Long, color: Color) {
    if (values.size < 2) return
    val step = size.width / (values.size - 1)
    val points = values.mapIndexed { index, value -> Offset(index * step, size.height * (1f - value.toFloat() / ceiling)) }
    val line = Path().apply {
        moveTo(points.first().x, points.first().y)
        points.zipWithNext { from, to ->
            val middle = (from.x + to.x) / 2
            cubicTo(middle, from.y, middle, to.y, to.x, to.y)
        }
    }
    val fill = Path().apply {
        addPath(line)
        lineTo(points.last().x, size.height)
        lineTo(points.first().x, size.height)
        close()
    }
    drawPath(fill, Brush.verticalGradient(listOf(color.copy(alpha = FILL_ALPHA), color.copy(alpha = 0f))))
    drawPath(line, color, style = Stroke(width = LINE_WIDTH_DP * density))
}
