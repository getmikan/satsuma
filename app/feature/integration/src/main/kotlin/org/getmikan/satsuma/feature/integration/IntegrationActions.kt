package org.getmikan.satsuma.feature.integration

/** Everything the screen can ask for; keeps the section composables free of the ViewModel. */
internal data class IntegrationActions(
    val onIntentApiEnabled: (Boolean) -> Unit,
    val onSecretVisible: (Boolean) -> Unit,
    val onCopySecret: () -> Unit,
    val onRegenerateSecret: () -> Unit,
    /** Null below API 33, where only the user can add a tile. */
    val onAddTile: (() -> Unit)?,
)
