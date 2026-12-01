package org.getmikan.satsuma.feature.integration

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.ui.component.BackButton
import org.getmikan.satsuma.core.ui.component.SecureWindowWhile
import org.getmikan.satsuma.core.ui.notice.NoticeEffect
import org.koin.compose.viewmodel.koinViewModel

private val BOTTOM_PADDING = 24.dp

@Composable
fun IntegrationScreen(onBack: () -> Unit, viewModel: IntegrationViewModel = koinViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val clipLabel = stringResource(R.string.integration_secret_clip_label)
    val actions = IntegrationActions(
        onIntentApiEnabled = viewModel::setIntentApiEnabled,
        onSecretVisible = viewModel::setSecretVisible,
        onCopySecret = {
            state.secret?.let { secret ->
                SecretClipboard.copy(context, clipLabel, secret)
                if (SecretClipboard.needsOwnConfirmation()) viewModel.showNotice(R.string.integration_message_secret_copied)
            }
        },
        onRegenerateSecret = viewModel::regenerateSecret,
        onAddTile = rememberTileAddAction(viewModel::showNotice),
    )
    SecureWindowWhile(state.secretVisible)
    IntegrationContent(state, context.packageName, onBack, actions, viewModel::onNoticeShown)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun IntegrationContent(
    state: IntegrationUiState,
    packageName: String,
    onBack: () -> Unit,
    actions: IntegrationActions,
    onNoticeShown: () -> Unit,
) {
    val snackbar = remember { SnackbarHostState() }
    NoticeEffect(state.notice, snackbar, onNoticeShown)
    Scaffold(
        topBar = {
            TopAppBar(title = { Text(stringResource(R.string.integration_title)) }, navigationIcon = { BackButton(onBack) })
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        LazyColumn(Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(bottom = BOTTOM_PADDING)) {
            intentApiSection(state, actions)
            if (state.intentApiEnabled) controlExamplesSection(state, packageName)
            tileSection(actions.onAddTile)
        }
    }
}
