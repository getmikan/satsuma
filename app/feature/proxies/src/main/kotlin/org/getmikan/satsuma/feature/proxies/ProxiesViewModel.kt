package org.getmikan.satsuma.feature.proxies

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.citrus.model.ChainHealth
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.GroupKind
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.error.loadState
import org.getmikan.satsuma.core.data.proxies.ProxiesRepository
import org.getmikan.satsuma.core.data.proxies.ProxyGroup
import org.getmikan.satsuma.core.data.proxies.ProxyOverview
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.datastore.ProxySortOrder
import org.getmikan.satsuma.core.model.ProfileRef
import org.getmikan.satsuma.core.ui.notice.Notice

/**
 * Groups and nodes of the running core: choose, test delays, switch the tunnel mode, update
 * providers. While the core is stopped the groups come from the active profile, and a chosen node
 * is remembered for the core to take when it starts.
 */
@OptIn(ExperimentalCoroutinesApi::class)
class ProxiesViewModel(
    private val proxies: ProxiesRepository,
    private val daemon: DaemonRepository,
    private val preferences: AppPreferencesStore,
) : ViewModel() {
    private val local = MutableStateFlow(ProxiesUiState())
    private val reloads = MutableStateFlow(0)

    // A new core process (or a ready flip) means a new set of groups: load again.
    private val coreRun = daemon.status.map { status -> status?.citrus?.let { if (it.running && it.ready) it.pid else null } }.distinctUntilChanged()

    // Where the groups come from: the core once it is ready, the active profile while it is stopped.
    // Until the daemon's status is known, neither: the groups keep loading.
    private val source: Flow<GroupSource> = daemon.status.map { status ->
        val citrus = status?.citrus
        when {
            status == null -> GroupSource.Pending
            citrus?.running == true && citrus.ready -> GroupSource.Core(citrus.pid)
            citrus?.running == true -> GroupSource.Pending
            else -> GroupSource.Profile(status.activeProfile)
        }
    }.distinctUntilChanged()

    private val overview: Flow<LoadState<ProxyOverview>> = combine(reloads, source) { _, source -> source }
        .flatMapLatest { source ->
            when (source) {
                is GroupSource.Core -> load { proxies.overview() }
                GroupSource.Pending -> flowOf(LoadState.Loading)
                is GroupSource.Profile -> {
                    val profile = source.profile
                    if (profile == null) flowOf(LoadState.Ready(NO_GROUPS)) else load { proxies.profileOverview(profile) ?: NO_GROUPS }
                }
            }
        }
        .onStart { emit(LoadState.Loading) }
        // A fresh load carries the delays Citrus recorded, including the ones tested here.
        .onEach { if (it is LoadState.Ready) local.update { state -> state.copy(testedDelays = emptyMap()) } }

    private val chainHealth: Flow<Map<String, ChainHealth>> = coreRun.flatMapLatest { pid ->
        if (pid == null) flowOf(emptyMap()) else proxies.chainHealth().scan(emptyMap()) { known, event -> known + (event.chain to event) }
    }

    val state: StateFlow<ProxiesUiState> = combine(
        combine(daemon.connection, daemon.status) { connection, status -> Triple(connection, status?.citrus?.running == true, status?.activeProfile?.name) },
        overview,
        chainHealth,
        preferences.preferences.map { it.proxySortOrder },
        local,
    ) { (connection, running, profileName), overview, health, sortOrder, local ->
        local.copy(
            connection = connection,
            coreRunning = running,
            activeProfileName = profileName,
            overview = overview,
            chainHealth = health,
            sortOrder = sortOrder,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), ProxiesUiState())

    fun connect() = daemon.connect()

    fun refresh() {
        local.update { it.copy(refreshing = true) }
        reloads.update { it + 1 }
    }

    fun setQuery(query: String) = local.update { it.copy(query = query) }

    fun setSortOrder(order: ProxySortOrder) {
        viewModelScope.launch { preferences.setProxySortOrder(order) }
    }

    fun select(group: ProxyGroup, node: String) {
        if (!group.kind.selectable || group.now == node) return
        if (!state.value.coreRunning) {
            // Only a selector keeps a choice the core can take at start (restoreSelections).
            if (group.kind != GroupKind.SELECTOR) return
            onGroup(group.name) {
                proxies.remember(group.name, node)
                refresh()
            }
            return
        }
        onGroup(group.name) {
            proxies.select(group.name, node)
            refresh()
        }
    }

    fun testGroup(group: ProxyGroup) {
        if (!state.value.coreRunning) return
        onGroup(group.name) {
            val delays = proxies.testGroup(group)
            val tested = group.members.associate { it.name to delays[it.name] }
            local.update { it.copy(testedDelays = it.testedDelays + tested) }
        }
    }

    fun setMode(mode: CitrusMode) {
        viewModelScope.launch {
            attempt(::fail) { proxies.setMode(mode) } ?: return@launch
            refresh()
        }
    }

    fun loadProviders() {
        local.update { it.copy(providers = LoadState.Loading) }
        viewModelScope.launch {
            val loaded = attempt(onFailure = { error -> local.update { it.copy(providers = LoadState.Failed(error)) } }) { proxies.providers() }
            if (loaded != null) local.update { it.copy(providers = LoadState.Ready(loaded)) }
        }
    }

    fun updateProvider(name: String) = onProvider(name, R.string.proxies_provider_updated) { proxies.updateProvider(name) }

    fun healthCheckProvider(name: String) = onProvider(name, R.string.proxies_provider_checked) { proxies.healthCheckProvider(name) }

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    // No Loading here: a refresh keeps the groups on screen until the new ones arrive.
    private fun load(block: suspend () -> ProxyOverview): Flow<LoadState<ProxyOverview>> = flow {
        val loaded = loadState { block() }
        local.update { it.copy(refreshing = false) }
        emit(loaded)
    }

    private fun onGroup(name: String, block: suspend () -> Unit) {
        if (name in local.value.busyGroups) return
        local.update { it.copy(busyGroups = it.busyGroups + name) }
        viewModelScope.launch {
            attempt(::fail) { block() }
            local.update { it.copy(busyGroups = it.busyGroups - name) }
        }
    }

    private fun onProvider(name: String, done: Int, block: suspend () -> Unit) {
        if (name in local.value.busyProviders) return
        local.update { it.copy(busyProviders = it.busyProviders + name) }
        viewModelScope.launch {
            val succeeded = attempt(::fail) { block() } != null
            local.update { it.copy(busyProviders = it.busyProviders - name, notice = if (succeeded) Notice.Done(done) else it.notice) }
            if (succeeded) refresh()
        }
    }

    private fun fail(error: AppError) = local.update { it.copy(notice = Notice.Failure(error)) }

    private sealed interface GroupSource {
        data class Core(val pid: Int) : GroupSource

        data object Pending : GroupSource

        data class Profile(val profile: ProfileRef?) : GroupSource
    }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
        val NO_GROUPS = ProxyOverview(CitrusMode.RULE, emptyList())
    }
}
