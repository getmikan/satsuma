package org.getmikan.satsuma.core.data.apps

/** The apps of one Android user, sorted by label. */
data class UserApps(
    val userId: Int,
    val kind: UserProfileKind,
    val apps: List<AppEntry>,
)
