package org.getmikan.satsuma.feature.apps

import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.model.GuardSettings
import org.getmikan.satsuma.core.model.SplitMode
import org.getmikan.satsuma.core.model.TrustedWifi
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class AppsUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    val sections: LoadState<List<AppSection>> = LoadState.Loading,
    val splitMode: SplitMode = SplitMode.ALL,
    val guard: GuardSettings = GuardSettings(),
    val trustedWifi: List<TrustedWifi> = emptyList(),
    val query: String = "",
    val showSystem: Boolean = false,
    /** Private DNS is pinned to a provider hostname: lookups, locked apps' included, go past the proxy. */
    val privateDnsBypass: Boolean = false,
    val notice: Notice? = null,
)
