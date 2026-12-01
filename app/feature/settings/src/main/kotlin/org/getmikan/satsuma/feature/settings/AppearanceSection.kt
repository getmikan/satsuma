package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.datastore.AppLanguage
import org.getmikan.satsuma.core.datastore.ThemeMode
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SwitchRow

@Composable
internal fun AppearanceSection(state: SettingsUiState, viewModel: SettingsViewModel) {
    Column {
        SectionHeader(stringResource(R.string.settings_section_app))
        ChoiceRow(
            title = stringResource(R.string.settings_theme),
            options = ThemeMode.entries,
            selected = state.preferences.themeMode,
            label = { stringResource(it.labelRes()) },
            onSelect = viewModel::setThemeMode,
        )
        SwitchRow(
            title = stringResource(R.string.settings_dynamic_color),
            checked = state.preferences.dynamicColor,
            onCheckedChange = viewModel::setDynamicColor,
            summary = stringResource(R.string.settings_dynamic_color_summary),
        )
        ChoiceRow(
            title = stringResource(R.string.settings_language),
            options = AppLanguage.entries,
            selected = state.language,
            label = { stringResource(it.labelRes()) },
            onSelect = viewModel::setLanguage,
        )
    }
}

private fun ThemeMode.labelRes(): Int = when (this) {
    ThemeMode.SYSTEM -> R.string.settings_theme_system
    ThemeMode.LIGHT -> R.string.settings_theme_light
    ThemeMode.DARK -> R.string.settings_theme_dark
}

private fun AppLanguage.labelRes(): Int = when (this) {
    AppLanguage.SYSTEM -> R.string.settings_language_system
    AppLanguage.RUSSIAN -> R.string.settings_language_russian
    AppLanguage.ENGLISH -> R.string.settings_language_english
}
