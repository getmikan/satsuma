package org.getmikan.satsuma.feature.automation

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

fun NavGraphBuilder.automationScreen(onBack: () -> Unit) {
    composable<AutomationRoute> {
        AutomationScreen(onBack = onBack)
    }
}
