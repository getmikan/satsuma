package org.getmikan.satsuma.ui.theme

import androidx.compose.material3.Typography
import androidx.compose.ui.text.TextStyle

/** Tabular figures: speeds, counters and delays change every second and must not jitter. */
private const val TABULAR_FIGURES = "tnum"

private fun TextStyle.tabular(): TextStyle = copy(fontFeatureSettings = TABULAR_FIGURES)

/** The Material 3 type scale with tabular figures everywhere numbers are read live. */
val SatsumaTypography: Typography = Typography().run {
    copy(
        headlineSmall = headlineSmall.tabular(),
        titleLarge = titleLarge.tabular(),
        titleMedium = titleMedium.tabular(),
        bodyLarge = bodyLarge.tabular(),
        bodyMedium = bodyMedium.tabular(),
        bodySmall = bodySmall.tabular(),
        labelLarge = labelLarge.tabular(),
        labelMedium = labelMedium.tabular(),
        labelSmall = labelSmall.tabular(),
    )
}
