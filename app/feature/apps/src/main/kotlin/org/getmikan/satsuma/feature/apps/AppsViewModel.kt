package org.getmikan.satsuma.feature.apps

import android.graphics.Bitmap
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
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.apps.AppEntry
import org.getmikan.satsuma.core.data.apps.AppsRepository
import org.getmikan.satsuma.core.data.apps.InstalledAppInfo
import org.getmikan.satsuma.core.data.apps.UserApps
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.error.loadState
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.model.AppRef
import org.getmikan.satsuma.core.model.LockedApp
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.SplitMode
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

/** Split tunneling and the Anti-Leak Lock per app and Android user; every change is one settings update. */
@OptIn(ExperimentalCoroutinesApi::class)
class AppsViewModel(
    private val apps: AppsRepository,
    private val appInfo: InstalledAppInfo,
    private val settings: SettingsRepository,
    private val daemon: DaemonRepository,
    private val preferences: AppPreferencesStore,
) : ViewModel() {
    private val query = MutableStateFlow("")
    private val notice = MutableStateFlow<Notice?>(null)
    private val reloads = MutableStateFlow(0)

    private val installed: Flow<LoadState<List<UserApps>>> =
        combine(reloads, daemon.connection.map { it is DaemonConnectionState.Connected }.distinctUntilChanged()) { _, connected -> connected }
            .flatMapLatest { connected -> if (connected) loadApps() else flowOf(LoadState.Loading) }

    val state: StateFlow<AppsUiState> = combine(
        combine(daemon.connection, installed, settings.settings) { connection, installed, settings -> Triple(connection, installed, settings) },
        query,
        preferences.preferences.map { it.showSystemApps },
        notice,
        daemon.network.map { it?.privateDns?.mode == PrivateDnsMode.HOSTNAME },
    ) { (connection, installed, current), query, showSystem, notice, privateDnsBypass ->
        AppsUiState(
            connection = connection,
            sections = sectionsOf(installed, current, query, showSystem),
            splitMode = current?.split?.mode ?: SplitMode.ALL,
            guard = current?.guard ?: AppsUiState().guard,
            trustedWifi = current?.trustedWifi.orEmpty(),
            query = query,
            showSystem = showSystem,
            privateDnsBypass = privateDnsBypass,
            notice = notice,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), AppsUiState())

    fun connect() = daemon.connect()

    fun reload() = reloads.update { it + 1 }

    fun setQuery(text: String) = query.update { text }

    fun setShowSystem(show: Boolean) {
        viewModelScope.launch { preferences.setShowSystemApps(show) }
    }

    suspend fun icon(entry: AppEntry, sizePx: Int): Bitmap? = appInfo.icon(entry.packageName, entry.userId, sizePx)

    fun setSplitMode(mode: SplitMode) = edit { it.copy(split = it.split.copy(mode = mode)) }

    fun setSplit(entry: AppEntry, selected: Boolean) = edit { current ->
        val ref = AppRef(entry.packageName, entry.userId)
        val apps = current.split.apps.filterNot { it == ref } + listOfNotNull(ref.takeIf { selected })
        current.copy(split = current.split.copy(apps = apps))
    }

    fun setGuardEnabled(enabled: Boolean) = edit { it.copy(guard = it.guard.copy(enabled = enabled)) }

    fun setLocked(entry: AppEntry, locked: Boolean) = edit { current ->
        val others = current.guard.locked.filterNot { it.packageName == entry.packageName && it.userId == entry.userId }
        val added = LockedApp(entry.packageName, entry.userId, allowTrustedHome = false).takeIf { locked }
        current.copy(guard = current.guard.copy(locked = others + listOfNotNull(added)))
    }

    fun setTrustedHome(entry: AppEntry, allowed: Boolean) = edit { current ->
        val locked = current.guard.locked.map {
            if (it.packageName == entry.packageName && it.userId == entry.userId) it.copy(allowTrustedHome = allowed) else it
        }
        current.copy(guard = current.guard.copy(locked = locked))
    }

    fun onNoticeShown() = notice.update { null }

    private fun edit(transform: (Settings) -> Settings) {
        viewModelScope.launch {
            attempt(onFailure = { error: AppError -> notice.update { Notice.Failure(error) } }) { settings.update(transform) }
        }
    }

    private fun loadApps(): Flow<LoadState<List<UserApps>>> = flow {
        emit(LoadState.Loading)
        emit(loadState { apps.installedApps() })
    }

    private fun sectionsOf(installed: LoadState<List<UserApps>>, current: Settings?, query: String, showSystem: Boolean): LoadState<List<AppSection>> {
        if (installed !is LoadState.Ready) return installed as? LoadState.Failed ?: LoadState.Loading
        if (current == null) return LoadState.Loading
        val locked = current.guard.locked.associateBy { AppRef(it.packageName, it.userId) }
        return LoadState.Ready(AppFilter.sections(installed.value, current.split.apps.toSet(), locked, query, showSystem))
    }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}
