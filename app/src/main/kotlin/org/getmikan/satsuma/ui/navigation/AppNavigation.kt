package org.getmikan.satsuma.ui.navigation

import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.navigation.NavDestination
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import org.getmikan.satsuma.feature.apps.appsScreen
import org.getmikan.satsuma.feature.automation.AutomationRoute
import org.getmikan.satsuma.feature.automation.automationScreen
import org.getmikan.satsuma.feature.dashboard.DashboardRoute
import org.getmikan.satsuma.feature.dashboard.dashboardScreen
import org.getmikan.satsuma.feature.integration.IntegrationRoute
import org.getmikan.satsuma.feature.integration.integrationScreen
import org.getmikan.satsuma.feature.profiles.profileEditorScreen
import org.getmikan.satsuma.feature.profiles.profilesScreen
import org.getmikan.satsuma.feature.proxies.proxiesScreen
import org.getmikan.satsuma.feature.settings.settingsScreen
import org.getmikan.satsuma.feature.settings.zashboard.ZashboardRoute
import org.getmikan.satsuma.feature.settings.zashboardScreen
import org.getmikan.satsuma.feature.telemetry.telemetryScreen

/**
 * The bottom bar with the six top-level screens and the screens they open, which hide the bar.
 * Screens draw their own top bars; the bar's height (with the navigation bar inset) is consumed here.
 */
@Composable
fun AppNavigation(appVersion: String, modifier: Modifier = Modifier) {
    val navController = rememberNavController()
    val entry by navController.currentBackStackEntryAsState()
    val current = entry?.destination?.let(::topLevelOf)
    Scaffold(
        modifier = modifier,
        contentWindowInsets = WindowInsets(0),
        bottomBar = { if (current != null) BottomBar(current, onSelect = navController::navigateTopLevel) },
    ) { padding ->
        NavHost(
            navController = navController,
            startDestination = DashboardRoute,
            modifier = Modifier.padding(padding).consumeWindowInsets(padding),
        ) {
            dashboardScreen()
            proxiesScreen()
            profilesScreen(onOpenEditor = { route -> navController.navigate(route) })
            profileEditorScreen(onBack = navController::popBackStack)
            appsScreen(onOpenTrustedWifi = { navController.navigate(AutomationRoute) })
            telemetryScreen()
            settingsScreen(
                appVersion = appVersion,
                onOpenZashboard = { navController.navigate(ZashboardRoute) },
                onOpenAutomation = { navController.navigate(AutomationRoute) },
                onOpenIntegrations = { navController.navigate(IntegrationRoute) },
            )
            zashboardScreen(onBack = navController::popBackStack)
            automationScreen(onBack = navController::popBackStack)
            integrationScreen(onBack = navController::popBackStack)
        }
    }
}

private fun topLevelOf(destination: NavDestination): TopLevelDestination? =
    TopLevelDestination.entries.firstOrNull { top -> destination.hierarchy.any { it.hasRoute(top.route::class) } }

/** One copy of each top-level screen; switching keeps and restores each one's own back stack. */
private fun NavHostController.navigateTopLevel(destination: TopLevelDestination) {
    navigate(destination.route) {
        popUpTo(graph.findStartDestination().id) { saveState = true }
        launchSingleTop = true
        restoreState = true
    }
}
