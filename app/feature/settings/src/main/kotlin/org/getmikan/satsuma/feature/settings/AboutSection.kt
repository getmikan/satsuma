package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.SectionHeader

/** Versions of the app, the daemon and the core, and the license. */
@Composable
internal fun AboutSection(state: SettingsUiState, appVersion: String) {
    Column {
        SectionHeader(stringResource(R.string.settings_section_about))
        Column(Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(R.string.settings_about_app, appVersion), style = MaterialTheme.typography.bodyMedium)
            if (state.daemonVersion.isNotEmpty()) Text(stringResource(R.string.settings_about_daemon, state.daemonVersion), style = MaterialTheme.typography.bodyMedium)
            if (state.coreVersion.isNotEmpty()) Text(stringResource(R.string.settings_about_core, state.coreVersion), style = MaterialTheme.typography.bodyMedium)
            Text(stringResource(R.string.settings_about_license), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
