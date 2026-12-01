package org.getmikan.satsuma.feature.proxies

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable

fun NavGraphBuilder.proxiesScreen() {
    composable<ProxiesRoute> { ProxiesScreen() }
}
