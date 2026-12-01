package org.getmikan.satsuma.feature.profiles

import androidx.navigation.NavGraphBuilder
import androidx.navigation.compose.composable
import androidx.navigation.toRoute
import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorRoute
import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorScreen

fun NavGraphBuilder.profilesScreen(onOpenEditor: (ProfileEditorRoute) -> Unit) {
    composable<ProfilesRoute> { ProfilesScreen(onOpenEditor = onOpenEditor) }
}

fun NavGraphBuilder.profileEditorScreen(onBack: () -> Unit) {
    composable<ProfileEditorRoute> { entry -> ProfileEditorScreen(profileId = entry.toRoute<ProfileEditorRoute>().profileId, onBack = onBack) }
}
