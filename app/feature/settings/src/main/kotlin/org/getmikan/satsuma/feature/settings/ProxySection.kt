package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.model.Capabilities
import org.getmikan.satsuma.core.model.ProxyMode
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow
import org.getmikan.satsuma.core.ui.label.labelRes

/** The data plane, with what the kernel probe says about it, and autostart. */
@Composable
internal fun ProxySection(settings: Settings, capabilities: Capabilities?, viewModel: SettingsViewModel) {
    Column {
        SectionHeader(stringResource(R.string.settings_section_proxy))
        ChoiceRow(
            title = stringResource(R.string.settings_mode),
            options = ProxyMode.entries,
            selected = settings.mode,
            label = { stringResource(it.labelRes()) },
            onSelect = { mode -> viewModel.edit { it.copy(mode = mode) } },
            summary = stringResource(settings.mode.hintRes()),
        )
        if (capabilities != null && !ModeSupport.supported(settings.mode, capabilities)) {
            Text(
                stringResource(settings.mode.missingRes()),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.error,
                modifier = Modifier.padding(horizontal = 16.dp),
            )
        }
        SwitchRow(
            title = stringResource(R.string.settings_autostart),
            checked = settings.autostart,
            onCheckedChange = { enabled -> viewModel.edit { it.copy(autostart = enabled) } },
            summary = stringResource(R.string.settings_autostart_summary),
        )
    }
}

private fun ProxyMode.hintRes(): Int = when (this) {
    ProxyMode.TPROXY -> R.string.settings_mode_tproxy_hint
    ProxyMode.TUN -> R.string.settings_mode_tun_hint
    ProxyMode.REDIRECT -> R.string.settings_mode_redirect_hint
    ProxyMode.MIXED -> R.string.settings_mode_mixed_hint
}

private fun ProxyMode.missingRes(): Int = when (this) {
    ProxyMode.TPROXY -> R.string.settings_mode_tproxy_missing
    ProxyMode.TUN -> R.string.settings_mode_tun_missing
    ProxyMode.REDIRECT -> R.string.settings_mode_redirect_missing
    ProxyMode.MIXED -> R.string.settings_mode_mixed_missing
}
