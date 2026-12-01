package org.getmikan.satsuma.ui.navigation

import androidx.annotation.StringRes
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Apps
import androidx.compose.material.icons.filled.Description
import androidx.compose.material.icons.filled.Hub
import androidx.compose.material.icons.filled.Insights
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Speed
import androidx.compose.material.icons.outlined.Apps
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material.icons.outlined.Hub
import androidx.compose.material.icons.outlined.Insights
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.outlined.Speed
import androidx.compose.ui.graphics.vector.ImageVector
import org.getmikan.satsuma.R
import org.getmikan.satsuma.feature.apps.AppsRoute
import org.getmikan.satsuma.feature.dashboard.DashboardRoute
import org.getmikan.satsuma.feature.profiles.ProfilesRoute
import org.getmikan.satsuma.feature.proxies.ProxiesRoute
import org.getmikan.satsuma.feature.settings.SettingsRoute
import org.getmikan.satsuma.feature.telemetry.TelemetryRoute

/** The screens of the bottom bar, in its order. */
enum class TopLevelDestination(
    val route: Any,
    val icon: ImageVector,
    val selectedIcon: ImageVector,
    @param:StringRes val label: Int,
) {
    DASHBOARD(DashboardRoute, Icons.Outlined.Speed, Icons.Filled.Speed, R.string.nav_dashboard),
    PROXIES(ProxiesRoute, Icons.Outlined.Hub, Icons.Filled.Hub, R.string.nav_proxies),
    PROFILES(ProfilesRoute, Icons.Outlined.Description, Icons.Filled.Description, R.string.nav_profiles),
    APPS(AppsRoute, Icons.Outlined.Apps, Icons.Filled.Apps, R.string.nav_apps),
    TELEMETRY(TelemetryRoute, Icons.Outlined.Insights, Icons.Filled.Insights, R.string.nav_telemetry),
    SETTINGS(SettingsRoute, Icons.Outlined.Settings, Icons.Filled.Settings, R.string.nav_settings),
}
