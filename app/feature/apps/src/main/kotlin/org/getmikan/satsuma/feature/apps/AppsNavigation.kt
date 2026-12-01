package org.getmikan.satsuma.feature.apps

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

/** [onOpenTrustedWifi] opens the screen where trusted Wi-Fi networks are added; null hides the link. */
fun NavGraphBuilder.appsScreen(onOpenTrustedWifi: (() -> Unit)?) {
    composable<AppsRoute> { AppsScreen(onOpenTrustedWifi = onOpenTrustedWifi) }
}
