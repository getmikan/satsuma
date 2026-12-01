package org.getmikan.satsuma.ui.navigation

import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ShortNavigationBar
import androidx.compose.material3.ShortNavigationBarItem
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.sp

private val MIN_LABEL_SIZE = 9.sp

/** Six destinations on a phone: labels shrink to fit rather than wrap or cut. */
@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
internal fun BottomBar(current: TopLevelDestination, onSelect: (TopLevelDestination) -> Unit) {
    ShortNavigationBar {
        TopLevelDestination.entries.forEach { destination ->
            val selected = destination == current
            ShortNavigationBarItem(
                selected = selected,
                onClick = { onSelect(destination) },
                icon = { Icon(if (selected) destination.selectedIcon else destination.icon, contentDescription = null) },
                label = {
                    Text(
                        stringResource(destination.label),
                        maxLines = 1,
                        autoSize = TextAutoSize.StepBased(minFontSize = MIN_LABEL_SIZE, maxFontSize = MaterialTheme.typography.labelMedium.fontSize),
                    )
                },
            )
        }
    }
}
