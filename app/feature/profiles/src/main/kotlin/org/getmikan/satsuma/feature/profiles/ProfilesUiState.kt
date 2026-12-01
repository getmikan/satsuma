package org.getmikan.satsuma.feature.profiles

import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class ProfilesUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    val profiles: LoadState<List<ProfileItem>> = LoadState.Loading,
    /** Profiles with an action in flight: activate, update, delete, settings. */
    val busy: Set<String> = emptySet(),
    /** A subscription or a file is being added. */
    val adding: Boolean = false,
    val notice: Notice? = null,
    /** citrus -t output of a profile the daemon refused, shown in a dialog. */
    val checkOutput: String? = null,
)
