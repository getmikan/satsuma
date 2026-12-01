package org.getmikan.satsuma.feature.settings.zashboard

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/** Fetches where zashboard lives; the secret it carries lives only as long as this screen. */
class ZashboardViewModel(private val api: SatsumaDaemonApi) : ViewModel() {
    private val mutableState = MutableStateFlow<LoadState<ZashboardTarget>>(LoadState.Loading)
    val state: StateFlow<LoadState<ZashboardTarget>> = mutableState.asStateFlow()

    init {
        load()
    }

    fun load() {
        mutableState.value = LoadState.Loading
        viewModelScope.launch {
            val credentials = attempt(onFailure = { mutableState.value = LoadState.Failed(it) }) { api.citrusCredentials() } ?: return@launch
            val target = ZashboardTarget.from(credentials)
            mutableState.value = if (target != null) LoadState.Ready(target) else LoadState.Failed(AppError.CitrusUnreachable)
        }
    }
}
