package org.getmikan.satsuma.feature.proxies

import org.getmikan.satsuma.core.citrus.model.ChainHealth
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.proxies.ProviderSummary
import org.getmikan.satsuma.core.data.proxies.ProxyOverview
import org.getmikan.satsuma.core.datastore.ProxySortOrder
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

data class ProxiesUiState(
    val connection: DaemonConnectionState = DaemonConnectionState.Disconnected,
    val coreRunning: Boolean = false,
    /** The active profile: while the core is stopped its groups are shown. Null when none is chosen. */
    val activeProfileName: String? = null,
    val overview: LoadState<ProxyOverview> = LoadState.Loading,
    /** A pull to refresh or an automatic reload is under way; the old groups stay visible. */
    val refreshing: Boolean = false,
    val query: String = "",
    val sortOrder: ProxySortOrder = ProxySortOrder.PROFILE,
    /** Delays measured on this screen, by proxy name; null when the test failed. */
    val testedDelays: Map<String, Int?> = emptyMap(),
    /** Groups with a delay test or a selection in flight. */
    val busyGroups: Set<String> = emptySet(),
    /** The latest chain.health event of each chain since the core started. */
    val chainHealth: Map<String, ChainHealth> = emptyMap(),
    /** Null until the providers sheet asks for them. */
    val providers: LoadState<List<ProviderSummary>>? = null,
    val busyProviders: Set<String> = emptySet(),
    val notice: Notice? = null,
)
