package org.getmikan.satsuma.feature.profiles

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.getmikan.satsuma.core.data.profiles.ProfileItem
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.ConfirmDialog
import org.getmikan.satsuma.core.ui.component.SectionHeader

/** Update interval, the user's own rules and deletion of one profile. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ProfileSettingsSheet(profile: ProfileItem, viewModel: ProfilesViewModel, onDismiss: () -> Unit) {
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(Modifier.verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = 16.dp)) {
            Text(profile.name, style = MaterialTheme.typography.titleLarge, modifier = Modifier.padding(horizontal = 16.dp))
            profile.subscription?.let { subscription ->
                SectionHeader(stringResource(R.string.profiles_auto_update_label))
                Column(Modifier.padding(horizontal = 16.dp)) {
                    val current = AutoUpdateChoice.of(subscription.autoUpdateHours) ?: AutoUpdateChoice.DAILY
                    IntervalPicker(current, AutoUpdateChoice.FIXED, onChoose = { viewModel.setAutoUpdate(profile.id, it) })
                }
            }
            RulesEditor(profile.id, viewModel)
            SectionHeader(stringResource(R.string.profiles_danger_zone))
            OutlinedButton(
                onClick = { confirmDelete = true },
                colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error),
                modifier = Modifier.padding(horizontal = 16.dp),
            ) { Text(stringResource(R.string.profiles_delete)) }
        }
    }
    if (confirmDelete) {
        ConfirmDialog(
            title = stringResource(R.string.profiles_delete_title, profile.name),
            text = stringResource(R.string.profiles_delete_text),
            confirmLabel = stringResource(R.string.profiles_delete),
            destructive = true,
            onConfirm = {
                confirmDelete = false
                viewModel.delete(profile.id)
                onDismiss()
            },
            onDismiss = { confirmDelete = false },
        )
    }
}

@Composable
private fun RulesEditor(profileId: String, viewModel: ProfilesViewModel) {
    val stored by viewModel.overrides(profileId).collectAsStateWithLifecycle(initialValue = null)
    var text by rememberSaveable(profileId) { mutableStateOf("") }
    LaunchedEffect(stored) { stored?.let { text = it.joinToString("\n") } }
    val invalidLines = viewModel.invalidRuleLines(text)
    SectionHeader(stringResource(R.string.profiles_rules))
    Column(Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.profiles_rules_hint), style = MaterialTheme.typography.bodySmall)
        OutlinedTextField(
            value = text,
            onValueChange = { text = it },
            textStyle = MaterialTheme.typography.bodyMedium.merge(CodeTextStyle),
            isError = invalidLines.isNotEmpty(),
            supportingText = invalidLines.takeIf { it.isNotEmpty() }?.let { lines ->
                { Text(stringResource(R.string.profiles_rules_invalid, lines.joinToString(", "))) }
            },
            modifier = Modifier.fillMaxWidth().heightIn(min = 120.dp),
        )
        FilledTonalButton(onClick = { viewModel.saveOverrides(profileId, text) }, enabled = invalidLines.isEmpty() && stored != null) {
            Text(stringResource(R.string.profiles_rules_save))
        }
    }
}
