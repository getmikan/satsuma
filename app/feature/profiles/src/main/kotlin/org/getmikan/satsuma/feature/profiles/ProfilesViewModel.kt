package org.getmikan.satsuma.feature.profiles

import android.net.Uri
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onStart
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.error.toAppError
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.data.profiles.ProfileNames
import org.getmikan.satsuma.core.data.profiles.ProfileRepository
import org.getmikan.satsuma.core.data.profiles.RulesOverride
import org.getmikan.satsuma.core.data.profiles.SubscriptionUrls
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.notice.Notice

@OptIn(ExperimentalCoroutinesApi::class)
class ProfilesViewModel(
    private val repository: ProfileRepository,
    private val daemon: DaemonRepository,
    private val fileReader: ProfileFileReader,
) : ViewModel() {
    private data class LocalState(
        val busy: Set<String> = emptySet(),
        val adding: Boolean = false,
        val notice: Notice? = null,
        val checkOutput: String? = null,
    )

    private val local = MutableStateFlow(LocalState())
    private val reloads = MutableStateFlow(0)

    private val profiles: Flow<LoadState<List<ProfileItem>>> =
        combine(reloads, daemon.connection.map { it is DaemonConnectionState.Connected }.distinctUntilChanged()) { _, connected -> connected }
            .flatMapLatest { connected -> if (connected) load() else flowOf(LoadState.Loading) }

    val state: StateFlow<ProfilesUiState> = combine(daemon.connection, profiles, local) { connection, profiles, local ->
        ProfilesUiState(connection, profiles, local.busy, local.adding, local.notice, local.checkOutput)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), ProfilesUiState())

    fun connect() = daemon.connect()

    fun reload() = reloads.update { it + 1 }

    /** False when [url] is not an https link; the dialog shows the reason. */
    fun isValidUrl(url: String): Boolean = SubscriptionUrls.isValid(url)

    fun addSubscription(url: String, name: String, choice: AutoUpdateChoice) {
        if (!isValidUrl(url) || local.value.adding) return
        adding { repository.addSubscription(url, name, choice.hours) }
    }

    /** [fallbackName] names the profile when the file has no display name. */
    fun importFile(uri: Uri, fallbackName: String) {
        if (local.value.adding) return
        adding {
            val file = fileReader.read(uri)
            repository.importLocal(ProfileNames.of("", file.displayName, fallbackName), file.content)
        }
    }

    fun activate(id: String) = onProfile(id, R.string.profiles_activated) { repository.activate(id) }

    fun update(id: String) = onProfile(id, R.string.profiles_updated) { repository.updateSubscription(id) }

    fun delete(id: String) = onProfile(id, R.string.profiles_deleted) { repository.delete(id) }

    fun setAutoUpdate(id: String, choice: AutoUpdateChoice) {
        val hours = choice.hours ?: return
        onProfile(id, done = null) { repository.setAutoUpdateHours(id, hours) }
    }

    fun overrides(id: String): Flow<List<String>> = repository.overrides(id)

    /** Lines that are not rules, counted from 1; empty when every line is a rule. */
    fun invalidRuleLines(text: String): List<Int> =
        ruleLines(text).withIndex().filterNot { RulesOverride.isValidRule(it.value) }.map { it.index + 1 }

    fun saveOverrides(id: String, text: String) {
        val rules = ruleLines(text)
        if (!rules.all(RulesOverride::isValidRule)) return
        onProfile(id, R.string.profiles_rules_saved) { repository.setOverrides(id, rules) }
    }

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    fun dismissCheckOutput() = local.update { it.copy(checkOutput = null) }

    private fun load(): Flow<LoadState<List<ProfileItem>>> = repository.profiles()
        .map<List<ProfileItem>, LoadState<List<ProfileItem>>> { LoadState.Ready(it) }
        .onStart { emit(LoadState.Loading) }
        .catch { failure -> emit(LoadState.Failed(failure.toAppError() ?: throw failure)) }

    private fun adding(block: suspend () -> Unit) {
        local.update { it.copy(adding = true) }
        viewModelScope.launch {
            val added = attempt(::fail) { block() } != null
            local.update { it.copy(adding = false, notice = if (added) Notice.Done(R.string.profiles_added) else it.notice) }
        }
    }

    private fun onProfile(id: String, done: Int?, block: suspend () -> Unit) {
        if (id in local.value.busy) return
        local.update { it.copy(busy = it.busy + id) }
        viewModelScope.launch {
            val succeeded = attempt(::fail) { block() } != null
            local.update { state ->
                state.copy(busy = state.busy - id, notice = if (succeeded && done != null) Notice.Done(done) else state.notice)
            }
        }
    }

    private fun fail(error: AppError) {
        local.update { it.copy(notice = Notice.Failure(error), checkOutput = (error as? AppError.ConfigInvalid)?.output ?: it.checkOutput) }
    }

    private fun ruleLines(text: String): List<String> = text.lines().map(String::trim).filter(String::isNotEmpty)

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}
