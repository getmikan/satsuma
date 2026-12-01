package org.getmikan.satsuma.feature.apps

import org.getmikan.satsuma.core.data.apps.AppEntry

/** An app as the lists show it: selected for split tunneling, locked, allowed on trusted home Wi-Fi. */
data class AppRow(
    val entry: AppEntry,
    val split: Boolean,
    val locked: Boolean,
    val trustedHome: Boolean,
)
