package org.getmikan.satsuma.feature.profiles.editor

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.FactCheck
import androidx.compose.material.icons.outlined.Save
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.ui.component.BackButton
import org.getmikan.satsuma.core.ui.component.ConfirmDialog
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SecureWindowWhile
import org.getmikan.satsuma.core.ui.component.SkeletonList
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.getmikan.satsuma.feature.profiles.R
import org.koin.compose.viewmodel.koinViewModel
import org.koin.core.parameter.parametersOf

/** The whole profile is on screen, server passwords and share links included, so the window is kept out of screenshots. */
@Composable
fun ProfileEditorScreen(
    profileId: String,
    onBack: () -> Unit,
    viewModel: ProfileEditorViewModel = koinViewModel { parametersOf(profileId) },
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    SecureWindowWhile(true)
    var confirmDiscard by rememberSaveable { mutableStateOf(false) }
    val leave = { if (state.dirty) confirmDiscard = true else onBack() }
    BackHandler(onBack = leave)
    EditorScaffold(state, viewModel, onBack = leave)
    if (confirmDiscard) {
        ConfirmDialog(
            title = stringResource(R.string.editor_discard_title),
            text = stringResource(R.string.editor_discard_text),
            confirmLabel = stringResource(R.string.editor_discard),
            destructive = true,
            onConfirm = onBack,
            onDismiss = { confirmDiscard = false },
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun EditorScaffold(state: ProfileEditorUiState, viewModel: ProfileEditorViewModel, onBack: () -> Unit) {
    val snackbar = remember { SnackbarHostState() }
    var finding by rememberSaveable { mutableStateOf(false) }
    NoticeEffect(state.notice, snackbar, viewModel::onNoticeShown)
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(state.name.ifBlank { stringResource(R.string.editor_new_profile) }, maxLines = 1) },
                navigationIcon = { BackButton(onBack) },
                actions = {
                    IconButton(onClick = { finding = !finding }) { Icon(Icons.Outlined.Search, stringResource(R.string.editor_find)) }
                    IconButton(onClick = viewModel::check, enabled = !state.checking) { Icon(Icons.AutoMirrored.Outlined.FactCheck, stringResource(R.string.editor_check)) }
                    IconButton(onClick = viewModel::save, enabled = state.nameValid && !state.saving) { Icon(Icons.Outlined.Save, stringResource(R.string.editor_save)) }
                },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize().imePadding()) {
            when {
                state.loadError != null -> ErrorState(state.loadError, viewModel::load)
                !state.loaded -> SkeletonList()
                else -> EditorBody(state, viewModel, finding)
            }
        }
    }
}

@Composable
private fun EditorBody(state: ProfileEditorUiState, viewModel: ProfileEditorViewModel, finding: Boolean) {
    val text by viewModel.text.collectAsStateWithLifecycle()
    var query by rememberSaveable { mutableStateOf("") }
    var hit by rememberSaveable { mutableIntStateOf(0) }
    val hits = remember(text.text, query) { TextSearch.find(text.text, query) }
    val revealed = hits.getOrNull(hit)
    val go = { index: Int, found: List<Int>, length: Int ->
        hit = index
        found.getOrNull(index)?.let { start -> viewModel.select(start, start + length) }
    }
    Column(Modifier.fillMaxSize()) {
        EditorHeader(state, viewModel::onNameChange)
        if (finding) {
            FindBar(
                query = query,
                onQueryChange = { next ->
                    query = next
                    go(0, TextSearch.find(text.text, next), next.length)
                },
                current = hit.coerceAtMost((hits.size - 1).coerceAtLeast(0)),
                total = hits.size,
                onPrevious = { go(if (hit > 0) hit - 1 else hits.lastIndex, hits, query.length) },
                onNext = { go(if (hit < hits.lastIndex) hit + 1 else 0, hits, query.length) },
            )
        }
        CodeEditor(
            value = text,
            onValueChange = viewModel::onTextChange,
            revealOffset = if (finding) revealed else null,
            modifier = Modifier.weight(1f).fillMaxWidth(),
        )
        state.check?.let { CheckPanel(it) }
    }
}

/** The profile name and, for subscriptions, why lasting edits belong in the profile rules. */
@Composable
private fun EditorHeader(state: ProfileEditorUiState, onNameChange: (String) -> Unit) {
    OutlinedTextField(
        value = state.name,
        onValueChange = onNameChange,
        label = { Text(stringResource(R.string.editor_name)) },
        isError = !state.nameValid,
        singleLine = true,
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp),
    )
    if (state.subscription) {
        Text(
            stringResource(R.string.editor_subscription_warning),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.tertiary,
            modifier = Modifier.padding(horizontal = 16.dp),
        )
    }
}
