package org.getmikan.satsuma.feature.settings

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable
import org.getmikan.satsuma.feature.settings.zashboard.ZashboardRoute
import org.getmikan.satsuma.feature.settings.zashboard.ZashboardScreen

/** The automation and integration rows show only when their screens are wired in (non-null). */
fun NavGraphBuilder.settingsScreen(
    appVersion: String,
    onOpenZashboard: () -> Unit,
    onOpenAutomation: (() -> Unit)?,
    onOpenIntegrations: (() -> Unit)?,
) {
    composable<SettingsRoute> {
        SettingsScreen(
            appVersion = appVersion,
            onOpenZashboard = onOpenZashboard,
            onOpenAutomation = onOpenAutomation,
            onOpenIntegrations = onOpenIntegrations,
        )
    }
}

fun NavGraphBuilder.zashboardScreen(onBack: () -> Unit) {
    composable<ZashboardRoute> { ZashboardScreen(onBack = onBack) }
}
