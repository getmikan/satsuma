package org.getmikan.satsuma.feature.automation

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.model.HotspotPolicy
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.TrustedWifi
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.ui.notice.Notice

/** Trusted Wi-Fi, hotspot and Private DNS settings next to the network the daemon is on. */
class AutomationViewModel(
    private val api: SatsumaDaemonApi,
    private val daemon: DaemonRepository,
    private val settings: SettingsRepository,
) : ViewModel() {
    private val local = MutableStateFlow(AutomationUiState())

    val state: StateFlow<AutomationUiState> = combine(daemon.connection, settings.settings, daemon.network, local) { connection, current, network, local ->
        local.copy(connection = connection, settings = current, network = network)
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(STOP_TIMEOUT_MS), local.value)

    fun connect() = daemon.connect()

    fun onNoticeShown() = local.update { it.copy(notice = null) }

    /** Trusts the Wi-Fi the daemon is on now; root reads its SSID and BSSID, so no location permission. */
    fun addCurrentNetwork() = save {
        val wifi = api.networkSnapshot().wifi ?: return@save R.string.automation_no_wifi
        var refusal: Int? = null
        // Checked against every fresh read: another client may have added the network meanwhile.
        settings.update { current ->
            val check = TrustedWifiValidator.validate(wifi.ssid, wifi.bssid, label = "", existing = current.trustedWifi)
            refusal = (check as? TrustedWifiCheck.Invalid)?.problem?.message
            if (check is TrustedWifiCheck.Valid) current.copy(trustedWifi = current.trustedWifi + check.wifi) else current
        }
        refusal ?: R.string.automation_network_added
    }

    fun removeTrustedWifi(target: TrustedWifi) = change { current ->
        current.copy(trustedWifi = current.trustedWifi.filterNot { it.sameNetworkAs(target) })
    }

    fun renameTrustedWifi(target: TrustedWifi, label: String) {
        val trimmed = label.trim()
        if (!TrustedWifiValidator.labelFits(trimmed)) {
            local.update { it.copy(notice = Notice.Done(TrustedWifiProblem.LABEL_TOO_LONG.message)) }
            return
        }
        change { current ->
            current.copy(trustedWifi = current.trustedWifi.map { if (it.sameNetworkAs(target)) it.copy(label = trimmed) else it })
        }
    }

    fun setPauseOnTrustedWifi(enabled: Boolean) = change { it.copy(automation = it.automation.copy(pauseOnTrustedWifi = enabled)) }

    fun setHotspotPolicy(policy: HotspotPolicy) = change { it.copy(hotspot = it.hotspot.copy(policy = policy)) }

    fun setRejectDot853(enabled: Boolean) = change { it.copy(dns = it.dns.copy(rejectDot853 = enabled)) }

    private fun change(transform: (Settings) -> Settings) = save {
        settings.update(transform)
        null
    }

    /** Runs [edit], which returns the message to show, if any; daemon failures become notices. */
    private fun save(edit: suspend () -> Int?) {
        local.update { it.copy(pendingSaves = it.pendingSaves + 1) }
        viewModelScope.launch {
            val message = attempt(::fail) { edit() }
            local.update { state -> state.copy(pendingSaves = state.pendingSaves - 1, notice = message?.let(Notice::Done) ?: state.notice) }
        }
    }

    private fun fail(error: AppError) = local.update { it.copy(notice = Notice.Failure(error)) }

    private fun TrustedWifi.sameNetworkAs(other: TrustedWifi) = ssid == other.ssid && bssid == other.bssid

    private companion object {
        const val STOP_TIMEOUT_MS = 5_000L
    }
}
