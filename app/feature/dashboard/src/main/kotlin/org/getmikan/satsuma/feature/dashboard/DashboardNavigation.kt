package org.getmikan.satsuma.feature.dashboard

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

fun NavGraphBuilder.dashboardScreen() {
    composable<DashboardRoute> { DashboardScreen() }
}
