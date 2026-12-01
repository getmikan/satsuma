package org.getmikan.satsuma.feature.profiles

import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.ui.component.ConnectionGate
import org.getmikan.satsuma.core.ui.component.EmptyState
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorRoute
import org.koin.compose.viewmodel.koinViewModel

private val PROFILE_MIME_TYPES = arrayOf("application/yaml", "application/x-yaml", "text/yaml", "text/plain", "application/octet-stream")

@Composable
fun ProfilesScreen(onOpenEditor: (ProfileEditorRoute) -> Unit, viewModel: ProfilesViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val fallbackName = stringResource(R.string.profiles_imported_name)
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri: Uri? ->
        uri?.let { viewModel.importFile(it, fallbackName) }
    }
    var settingsFor by rememberSaveable { mutableStateOf<String?>(null) }
    ProfilesContent(state, ProfilesActions(viewModel, onOpenEditor, onImport = { picker.launch(PROFILE_MIME_TYPES) }, onOpenSettings = { settingsFor = it }))
    val selected = (state.profiles as? LoadState.Ready)?.value?.firstOrNull { it.id == settingsFor }
    if (selected != null) ProfileSettingsSheet(selected, viewModel, onDismiss = { settingsFor = null })
    state.checkOutput?.let { CheckOutputDialog(it, viewModel::dismissCheckOutput) }
}

/** Everything the list screen can ask for; built once from the view model. */
internal class ProfilesActions(
    val viewModel: ProfilesViewModel,
    val onOpenEditor: (ProfileEditorRoute) -> Unit,
    val onImport: () -> Unit,
    val onOpenSettings: (String) -> Unit,
)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ProfilesContent(state: ProfilesUiState, actions: ProfilesActions) {
    val snackbar = remember { SnackbarHostState() }
    var addingSubscription by rememberSaveable { mutableStateOf(false) }
    NoticeEffect(state.notice, snackbar, actions.viewModel::onNoticeShown)
    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(R.string.profiles_title)) }) },
        snackbarHost = { SnackbarHost(snackbar) },
        floatingActionButton = {
            AddProfileMenu(
                busy = state.adding,
                onAddSubscription = { addingSubscription = true },
                onImport = actions.onImport,
                onCreate = { actions.onOpenEditor(ProfileEditorRoute()) },
            )
        },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            ConnectionGate(state.connection, actions.viewModel::connect) { ProfileList(state, actions) }
        }
    }
    if (addingSubscription) {
        AddSubscriptionDialog(
            isValidUrl = actions.viewModel::isValidUrl,
            onAdd = { url, name, choice ->
                actions.viewModel.addSubscription(url, name, choice)
                addingSubscription = false
            },
            onDismiss = { addingSubscription = false },
        )
    }
}

@Composable
private fun ProfileList(state: ProfilesUiState, actions: ProfilesActions) {
    when (val profiles = state.profiles) {
        LoadState.Loading -> SkeletonList()
        is LoadState.Failed -> ErrorState(profiles.error, actions.viewModel::reload)
        is LoadState.Ready -> if (profiles.value.isEmpty()) NoProfiles() else ProfileCards(profiles.value, state.busy, actions)
    }
}

@Composable
private fun NoProfiles() {
    EmptyState(
        icon = Icons.Outlined.Description,
        title = stringResource(R.string.profiles_empty_title),
        body = stringResource(R.string.profiles_empty_body),
    )
}

@Composable
private fun ProfileCards(profiles: List<ProfileItem>, busy: Set<String>, actions: ProfilesActions) {
    LazyColumn(
        contentPadding = PaddingValues(start = 16.dp, top = 16.dp, end = 16.dp, bottom = FAB_CLEARANCE),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        items(profiles, key = { it.id }) { profile ->
            ProfileCard(
                profile = profile,
                busy = profile.id in busy,
                onActivate = { actions.viewModel.activate(profile.id) },
                onUpdate = { actions.viewModel.update(profile.id) },
                onEdit = { actions.onOpenEditor(ProfileEditorRoute(profile.id)) },
                onSettings = { actions.onOpenSettings(profile.id) },
            )
        }
    }
}

private val FAB_CLEARANCE = 96.dp
