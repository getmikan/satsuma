package org.getmikan.satsuma.feature.automation

import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.model.PrivateDns
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

/** The daemon applies reject_dot_853 only while Private DNS is off or automatic, so no mode needs a warning before it. */
internal fun LazyListScope.privateDnsSection(state: AutomationUiState, settings: Settings, actions: AutomationActions) {
    val privateDns = state.network?.privateDns ?: PrivateDns()
    item(key = "dns_header") {
        SectionHeader(stringResource(R.string.automation_dns_title), summary = stringResource(R.string.automation_dns_hint))
    }
    item(key = "dns_mode") {
        Text(
            stringResource(R.string.automation_dns_mode, privateDns.modeLabel()),
            Modifier.padding(horizontal = BLOCK_INSET),
            style = MaterialTheme.typography.bodyLarge,
        )
    }
    item(key = "dns_reject") {
        SwitchRow(
            title = stringResource(R.string.automation_dns_reject_title),
            checked = settings.dns.rejectDot853,
            onCheckedChange = actions.onRejectDot853,
            summary = stringResource(R.string.automation_dns_reject_summary),
            enabled = !state.saving,
        )
    }
    if (state.privateDnsStrict) {
        item(key = "dns_strict_warning") {
            Text(
                stringResource(R.string.automation_dns_strict_warning),
                Modifier.padding(horizontal = BLOCK_INSET),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.error,
            )
        }
    }
}

@Composable
private fun PrivateDns.modeLabel(): String = when (mode) {
    PrivateDnsMode.OFF -> stringResource(R.string.automation_dns_mode_off)
    PrivateDnsMode.OPPORTUNISTIC -> stringResource(R.string.automation_dns_mode_opportunistic)
    PrivateDnsMode.HOSTNAME -> stringResource(R.string.automation_dns_mode_hostname, hostname)
    PrivateDnsMode.UNKNOWN -> stringResource(R.string.automation_dns_mode_unknown)
}
