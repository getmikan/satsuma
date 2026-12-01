package org.getmikan.satsuma.feature.apps

import org.getmikan.satsuma.core.data.apps.UserProfileKind

/** The visible apps of one Android user. */
data class AppSection(
    val userId: Int,
    val kind: UserProfileKind,
    val rows: List<AppRow>,
)
