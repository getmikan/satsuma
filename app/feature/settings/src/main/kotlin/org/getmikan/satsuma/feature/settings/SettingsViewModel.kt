package org.getmikan.satsuma.feature.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.datastore.AppLanguage
import org.getmikan.satsuma.core.datastore.AppLanguageSwitcher
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.datastore.ThemeMode
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.CoreUpdateChannel
import org.getmikan.satsuma.core.model.CoreUpdateProgress
import org.getmikan.satsuma.core.model.CoreUpdateState
import org.getmikan.satsuma.core.model.CoreUpdateTarget
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.ui.notice.Notice

/** App preferences and the daemon settings; every daemon change is one compare-and-swap update. */
class SettingsViewModel(
    private val api: SatsumaDaemonApi,
    private val settings: SettingsRepository,
    private val daemon: DaemonRepository,
    private val preferences: AppPreferencesStore,
    private val language: AppLanguageSwitcher,
) : ViewModel() {
    private val local = MutableStateFlow(SettingsUiState(language = language.current()))

    private val updates = daemon.events.filterIsInstance<DaemonEvent.CoreUpdate>()
        .scan(emptyMap<CoreUpdateTarget, CoreUpdateProgress>()) { known, event -> known + (event.progress.target to event.progress) }

    val state: StateFlow<SettingsUiState> = combine(
        combine(daemon.connection, settings.settings, daemon.status) { connection, current, status -> Triple(connection, current, status) },
        preferences.preferences,
        updates,
        local,
    ) { (connection, current, status), preferences, updates, local ->
        local.copy(
            connection = connection,
            settings = current,
            capabilities = status?.engine?.capabilities,
            daemonVersion = status?.daemon?.version.orEmpty(),
            coreVersion = status?.citrus?.version.orEmpty(),
            ageKeyConfigured = status?.daemon?.ageKeyConfigured,
            preferences = preferences,
            updates = local.updates + updates,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), local.value)

    fun connect() = daemon.connect()

    fun setThemeMode(mode: ThemeMode) {
        viewModelScope.launch { preferences.setThemeMode(mode) }
    }

    fun setDynamicColor(enabled: Boolean) {
        viewModelScope.launch { preferences.setDynamicColor(enabled) }
    }

    fun setLanguage(choice: AppLanguage) {
        language.apply(choice)
        local.update { it.copy(language = choice) }
    }

    fun edit(transform: (Settings) -> Settings) {
        viewModelScope.launch {
            attempt(::fail) { settings.update(transform) }
        }
    }

    /** Applies a typed list after the screen validated it; invalid input never reaches the daemon. */
    fun setExcludedInterfaces(input: ListInput) {
        if (!input.valid) return
        edit { it.copy(ipv6 = it.ipv6.copy(excludeIfaces = input.values)) }
    }

    fun setDesyncDomains(input: ListInput) {
        if (!input.valid) return
        edit { it.copy(core = it.core.copy(desync = it.core.desync.copy(domains = input.values))) }
    }

    fun isValidAgeKey(key: String): Boolean = ContractPatterns.AGE_SECRET_KEY.matches(key.trim())

    /**
     * Sends the key to the daemon, the only place it is kept; an empty key removes it. The daemon
     * announces its new status after that, which updates [SettingsUiState.ageKeyConfigured].
     */
    fun setAgeKey(key: String) {
        val trimmed = key.trim()
        if (trimmed.isNotEmpty() && !isValidAgeKey(trimmed)) return
        viewModelScope.launch {
            val configured = attempt(::fail) { api.setAgeKey(trimmed) } ?: return@launch
            val done = if (configured) R.string.settings_age_key_saved else R.string.settings_age_key_removed
            local.update { it.copy(notice = Notice.Done(done)) }
        }
    }

    fun setUpdateChannel(channel: CoreUpdateChannel) = local.update { it.copy(updateChannel = channel) }

    fun startUpdate(target: CoreUpdateTarget) {
        viewModelScope.launch {
            val result = attempt(::fail) { api.updateCore(target, local.value.updateChannel) } ?: return@launch
            val progress = CoreUpdateProgress(
                target = target,
                state = if (result.started) CoreUpdateState.STARTED else CoreUpdateState.FAILED,
                message = result.message,
            )
            local.update { it.copy(updates = it.updates + (target to progress)) }
        }
    }

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    private fun fail(error: AppError) = local.update { it.copy(notice = Notice.Failure(error)) }

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}
