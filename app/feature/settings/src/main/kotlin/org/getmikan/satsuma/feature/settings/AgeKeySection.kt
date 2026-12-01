package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.input.clearText
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedSecureTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.SectionHeader

/**
 * The age identity for encrypted profiles. The field is masked and not saved with the screen
 * state; the key goes to the daemon, the only place it is kept, and the field is cleared.
 */
@Composable
internal fun AgeKeySection(configured: Boolean?, viewModel: SettingsViewModel) {
    val key = rememberTextFieldState()
    val text = key.text.toString()
    val valid = viewModel.isValidAgeKey(text)
    Column {
        SectionHeader(stringResource(R.string.settings_section_age))
        Column(Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(R.string.settings_age_summary), style = MaterialTheme.typography.bodySmall)
            configured?.let {
                Text(stringResource(if (it) R.string.settings_age_configured else R.string.settings_age_not_configured), style = MaterialTheme.typography.bodyMedium)
            }
            OutlinedSecureTextField(
                state = key,
                label = { Text(stringResource(R.string.settings_age_key)) },
                isError = text.isNotEmpty() && !valid,
                modifier = Modifier.fillMaxWidth(),
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilledTonalButton(onClick = {
                    viewModel.setAgeKey(text)
                    key.clearText()
                }, enabled = valid) { Text(stringResource(R.string.settings_age_save)) }
                OutlinedButton(onClick = { viewModel.setAgeKey("") }) { Text(stringResource(R.string.settings_age_remove)) }
            }
        }
    }
}
