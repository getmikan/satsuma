package org.getmikan.satsuma.feature.integration

import androidx.annotation.StringRes
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import java.io.IOException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.ui.notice.Notice
import org.getmikan.satsuma.feature.integration.control.ControlApiSwitch
import org.getmikan.satsuma.feature.integration.control.ControlSecretStore

class IntegrationViewModel(
    private val apiSwitch: ControlApiSwitch,
    private val secrets: ControlSecretStore,
    private val logger: Logger,
) : ViewModel() {
    private val mutableState = MutableStateFlow(IntegrationUiState(intentApiEnabled = apiSwitch.isEnabled()))
    val state: StateFlow<IntegrationUiState> = mutableState.asStateFlow()

    init {
        viewModelScope.launch {
            secrets.secret.collect { secret -> mutableState.update { it.copy(secret = secret) } }
        }
    }

    /** The secret is stored before the receiver is enabled, so the API never runs without one. */
    fun setIntentApiEnabled(enabled: Boolean) = launchUpdate {
        if (enabled) secrets.ensure()
        apiSwitch.setEnabled(enabled)
        mutableState.update { it.copy(intentApiEnabled = apiSwitch.isEnabled(), secretVisible = false) }
        null
    }

    /** Every automation that holds the old secret stops working. */
    fun regenerateSecret() = launchUpdate {
        secrets.regenerate()
        R.string.integration_message_secret_regenerated
    }

    fun setSecretVisible(visible: Boolean) = mutableState.update { it.copy(secretVisible = visible) }

    fun showNotice(@StringRes message: Int) = mutableState.update { it.copy(notice = Notice.Done(message)) }

    fun onNoticeShown() = mutableState.update { it.copy(notice = null) }

    /** Runs [block], which returns the message to show, if any. */
    private fun launchUpdate(block: suspend () -> Int?) {
        viewModelScope.launch {
            mutableState.update { it.copy(busy = true) }
            val message = try {
                block()
            } catch (e: IOException) {
                logger.warn(TAG, "secret store write failed (${e.javaClass.simpleName})")
                R.string.integration_message_save_failed
            }
            mutableState.update { state -> state.copy(busy = false, notice = message?.let(Notice::Done) ?: state.notice) }
        }
    }

    private companion object {
        const val TAG = "Integration"
    }
}
