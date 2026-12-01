package org.getmikan.satsuma.feature.apps

import org.getmikan.satsuma.core.data.apps.UserApps
import org.getmikan.satsuma.core.model.AppRef
import org.getmikan.satsuma.core.model.LockedApp

/** Builds the visible sections: search by label or package; system apps only on request or when chosen. */
internal object AppFilter {
    fun sections(
        users: List<UserApps>,
        split: Set<AppRef>,
        locked: Map<AppRef, LockedApp>,
        query: String,
        showSystem: Boolean,
    ): List<AppSection> = users.mapNotNull { user ->
        val rows = user.apps
            .map { entry ->
                val ref = AppRef(entry.packageName, entry.userId)
                AppRow(entry, split = ref in split, locked = ref in locked, trustedHome = locked[ref]?.allowTrustedHome == true)
            }
            .filter { row -> (showSystem || !row.entry.system || row.split || row.locked) && matches(row, query.trim()) }
        rows.takeIf { it.isNotEmpty() }?.let { AppSection(user.userId, user.kind, it) }
    }

    private fun matches(row: AppRow, query: String): Boolean =
        query.isEmpty() || row.entry.label.contains(query, ignoreCase = true) || row.entry.packageName.contains(query, ignoreCase = true)
}
