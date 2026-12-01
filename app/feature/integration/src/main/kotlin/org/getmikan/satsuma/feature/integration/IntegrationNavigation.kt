package org.getmikan.satsuma.feature.integration

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

fun NavGraphBuilder.integrationScreen(onBack: () -> Unit) {
    composable<IntegrationRoute> {
        IntegrationScreen(onBack = onBack)
    }
}
