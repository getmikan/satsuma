package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.model.CaRoots
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.DesyncMethod
import org.getmikan.satsuma.core.model.LogLevel
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

private const val MAX_DESYNC_DOMAINS = 1024

/** Citrus options the daemon writes into the runtime config. */
@Composable
internal fun CoreSection(settings: Settings, viewModel: SettingsViewModel) {
    val core = settings.core
    Column {
        SectionHeader(stringResource(R.string.settings_section_core))
        ChoiceRow(
            title = stringResource(R.string.settings_log_level),
            options = LogLevel.entries,
            selected = core.logLevel,
            label = { stringResource(it.labelRes()) },
            onSelect = { level -> viewModel.edit { it.copy(core = it.core.copy(logLevel = level)) } },
        )
        ChoiceRow(
            title = stringResource(R.string.settings_ca_roots),
            options = CaRoots.entries,
            selected = core.caRoots,
            label = { stringResource(it.labelRes()) },
            onSelect = { roots -> viewModel.edit { it.copy(core = it.core.copy(caRoots = roots)) } },
        )
        SwitchRow(
            title = stringResource(R.string.settings_bittorrent),
            checked = core.bittorrentDirect,
            onCheckedChange = { enabled -> viewModel.edit { it.copy(core = it.core.copy(bittorrentDirect = enabled)) } },
            summary = stringResource(R.string.settings_bittorrent_summary),
        )
        DesyncSettings(settings, viewModel)
    }
}

@Composable
private fun DesyncSettings(settings: Settings, viewModel: SettingsViewModel) {
    val desync = settings.core.desync
    SwitchRow(
        title = stringResource(R.string.settings_desync),
        checked = desync.enabled,
        onCheckedChange = { enabled -> viewModel.edit { it.copy(core = it.core.copy(desync = it.core.desync.copy(enabled = enabled))) } },
        summary = stringResource(R.string.settings_desync_summary),
    )
    ChoiceRow(
        title = stringResource(R.string.settings_desync_method),
        options = DesyncMethod.entries,
        selected = desync.method,
        label = { stringResource(it.labelRes()) },
        onSelect = { method -> viewModel.edit { it.copy(core = it.core.copy(desync = it.core.desync.copy(method = method))) } },
        enabled = desync.enabled,
    )
    ListField(
        label = stringResource(R.string.settings_desync_domains),
        stored = desync.domains,
        parse = { ListInput.parse(it, ContractPatterns.DOMAIN, MAX_DESYNC_DOMAINS, ContractPatterns.MAX_DOMAIN_LENGTH) },
        onSave = viewModel::setDesyncDomains,
        enabled = desync.enabled,
    )
}

private fun LogLevel.labelRes(): Int = when (this) {
    LogLevel.DEBUG -> R.string.settings_log_debug
    LogLevel.INFO -> R.string.settings_log_info
    LogLevel.WARNING -> R.string.settings_log_warning
    LogLevel.ERROR -> R.string.settings_log_error
    LogLevel.SILENT -> R.string.settings_log_silent
}

private fun CaRoots.labelRes(): Int = when (this) {
    CaRoots.BOTH -> R.string.settings_ca_both
    CaRoots.BUNDLE -> R.string.settings_ca_bundle
    CaRoots.SYSTEM -> R.string.settings_ca_system
}

private fun DesyncMethod.labelRes(): Int = when (this) {
    DesyncMethod.TLSREC -> R.string.settings_desync_tlsrec
    DesyncMethod.SPLIT -> R.string.settings_desync_split
    DesyncMethod.DISORDER -> R.string.settings_desync_disorder
    DesyncMethod.FAKE -> R.string.settings_desync_fake
}
