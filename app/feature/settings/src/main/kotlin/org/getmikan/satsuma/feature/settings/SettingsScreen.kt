package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Dashboard
import androidx.compose.material.icons.outlined.Extension
import androidx.compose.material.icons.outlined.SettingsSuggest
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.ui.component.LinkRow
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.SkeletonBlock
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

/** Rows that open other screens; the null ones are not shown. */
internal class SettingsLinks(
    val appVersion: String,
    val onOpenZashboard: () -> Unit,
    val onOpenAutomation: (() -> Unit)?,
    val onOpenIntegrations: (() -> Unit)?,
)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(
    appVersion: String,
    onOpenZashboard: () -> Unit,
    onOpenAutomation: (() -> Unit)?,
    onOpenIntegrations: (() -> Unit)?,
    viewModel: SettingsViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    val links = SettingsLinks(appVersion, onOpenZashboard, onOpenAutomation, onOpenIntegrations)
    NoticeEffect(state.notice, snackbar, viewModel::onNoticeShown)
    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(R.string.settings_title)) }) },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        LazyColumn(Modifier.padding(padding), contentPadding = PaddingValues(bottom = 24.dp)) {
            item(key = "appearance") { AppearanceSection(state, viewModel) }
            item(key = "daemon") { DaemonPart(state, viewModel, links) }
            item(key = "about") { AboutSection(state, links.appVersion) }
        }
    }
}

@Composable
private fun DaemonPart(state: SettingsUiState, viewModel: SettingsViewModel, links: SettingsLinks) {
    val settings = state.settings
    when {
        state.connection !is DaemonConnectionState.Connected -> DaemonOffline(state.connection, viewModel::connect)
        settings == null -> SkeletonBlock(height = 240.dp, modifier = Modifier.padding(16.dp))
        else -> DaemonSections(state, settings, viewModel, links)
    }
}

@Composable
private fun DaemonSections(state: SettingsUiState, settings: Settings, viewModel: SettingsViewModel, links: SettingsLinks) {
    Column {
        ProxySection(settings, state.capabilities, viewModel)
        SectionHeader(stringResource(R.string.settings_section_more))
        LinkRow(stringResource(R.string.settings_zashboard), links.onOpenZashboard, summary = stringResource(R.string.settings_zashboard_summary), icon = Icons.Outlined.Dashboard)
        links.onOpenAutomation?.let {
            LinkRow(stringResource(R.string.settings_automation), it, summary = stringResource(R.string.settings_automation_summary), icon = Icons.Outlined.SettingsSuggest)
        }
        links.onOpenIntegrations?.let {
            LinkRow(stringResource(R.string.settings_integrations), it, summary = stringResource(R.string.settings_integrations_summary), icon = Icons.Outlined.Extension)
        }
        Ipv6Section(settings, state.capabilities, viewModel)
        TunSection(settings, viewModel)
        CoreSection(settings, viewModel)
        AgeKeySection(state.ageKeyConfigured, viewModel)
        UpdatesSection(state, viewModel)
    }
}
