package org.getmikan.satsuma.core.data.apps

/** An app installed for one Android user; split tunneling and the lock address it by package and user. */
data class AppEntry(
    val packageName: String,
    val userId: Int,
    val label: String,
    val system: Boolean,
)
