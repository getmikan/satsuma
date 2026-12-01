package org.getmikan.satsuma.feature.settings

import org.getmikan.satsuma.core.datastore.AppLanguage
import org.getmikan.satsuma.core.datastore.AppPreferences
import org.getmikan.satsuma.core.model.Capabilities
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateProgress
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class SettingsUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    /** Null while the daemon settings load. */
    val settings: Settings? = null,
    val capabilities: Capabilities? = null,
    val daemonVersion: String = "",
    val coreVersion: String = "",
    val preferences: AppPreferences = AppPreferences(),
    val language: AppLanguage = AppLanguage.SYSTEM,
    val updateChannel: CoreUpdateChannel = CoreUpdateChannel.RELEASE,
    val updates: Map<CoreUpdateTarget, CoreUpdateProgress> = emptyMap(),
    /** Whether satsumad holds an age key; null until its status arrives. */
    val ageKeyConfigured: Boolean? = null,
    val notice: Notice? = null,
)
