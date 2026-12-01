package org.getmikan.satsuma.feature.telemetry

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

fun NavGraphBuilder.telemetryScreen() {
    composable<TelemetryRoute> { TelemetryScreen() }
}
