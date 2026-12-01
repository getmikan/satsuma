package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.model.Capabilities
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

private const val MAX_EXCLUDED_INTERFACES = 64

@Composable
internal fun Ipv6Section(settings: Settings, capabilities: Capabilities?, viewModel: SettingsViewModel) {
    val ipv6 = settings.ipv6
    val kernelIpv6 = capabilities?.ipv6 != false
    Column {
        SectionHeader(stringResource(R.string.settings_section_ipv6))
        SwitchRow(
            title = stringResource(R.string.settings_ipv6_proxy),
            checked = ipv6.proxy,
            onCheckedChange = { enabled -> viewModel.edit { it.copy(ipv6 = it.ipv6.copy(proxy = enabled)) } },
            summary = stringResource(if (kernelIpv6) R.string.settings_ipv6_proxy_summary else R.string.settings_ipv6_missing),
            enabled = kernelIpv6,
        )
        SwitchRow(
            title = stringResource(R.string.settings_ipv6_leaks),
            checked = ipv6.leakPrevention,
            onCheckedChange = { enabled -> viewModel.edit { it.copy(ipv6 = it.ipv6.copy(leakPrevention = enabled)) } },
            summary = stringResource(R.string.settings_ipv6_leaks_summary),
        )
        ListField(
            label = stringResource(R.string.settings_ipv6_excluded),
            stored = ipv6.excludeIfaces,
            parse = { ListInput.parse(it, ContractPatterns.INTERFACE_PATTERN, MAX_EXCLUDED_INTERFACES) },
            onSave = viewModel::setExcludedInterfaces,
        )
    }
}
