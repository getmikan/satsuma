package org.getmikan.satsuma.feature.integration

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.feature.integration.control.ControlCommand
import org.getmikan.satsuma.feature.integration.control.ControlContract
import org.getmikan.satsuma.feature.integration.control.ControlRequestHandler

private val CODE_COLUMN_WIDTH = 32.dp
private const val MILLIS_PER_SECOND = 1000L

internal fun LazyListScope.controlExamplesSection(state: IntegrationUiState, packageName: String) {
    item(key = "commands_header") {
        SectionHeader(
            stringResource(R.string.integration_commands_title),
            summary = stringResource(R.string.integration_commands_hint, ControlContract.EXTRA_COMMAND, ControlContract.EXTRA_SECRET),
        )
    }
    item(key = "commands") { CommandList() }
    item(key = "examples_header") {
        SectionHeader(stringResource(R.string.integration_examples_title), summary = stringResource(R.string.integration_examples_hint))
    }
    item(key = "examples") { Examples(state, packageName) }
    item(key = "results_header") {
        SectionHeader(stringResource(R.string.integration_results_title), summary = stringResource(R.string.integration_results_hint))
    }
    item(key = "results") { ResultList() }
}

@Composable
private fun CommandList() {
    Column(Modifier.padding(horizontal = BLOCK_INSET), verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING)) {
        ControlCommand.entries.forEach { command ->
            Column {
                Text(command.wireName, style = MaterialTheme.typography.titleSmall.merge(CodeTextStyle))
                Text(command.description(), style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

@Composable
private fun ControlCommand.description(): String = when (this) {
    ControlCommand.START -> stringResource(R.string.integration_command_start)
    ControlCommand.STOP -> stringResource(R.string.integration_command_stop)
    ControlCommand.TOGGLE -> stringResource(R.string.integration_command_toggle)
    ControlCommand.RESTART -> stringResource(R.string.integration_command_restart)
    ControlCommand.ACTIVATE_PROFILE ->
        stringResource(R.string.integration_command_activate_profile, ControlContract.EXTRA_PROFILE_ID)
}

@Composable
private fun Examples(state: IntegrationUiState, packageName: String) {
    val secret = state.secret?.takeIf { state.secretVisible } ?: stringResource(R.string.integration_secret_token)
    Column(Modifier.padding(horizontal = BLOCK_INSET), verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING)) {
        Text(stringResource(R.string.integration_example_adb), style = MaterialTheme.typography.titleMedium)
        CodeBlock(
            listOf(
                ControlExamples.adb(packageName, secret, ControlCommand.START),
                ControlExamples.adb(packageName, secret, ControlCommand.ACTIVATE_PROFILE, ControlExamples.SAMPLE_PROFILE_ID),
            ),
        )
        FieldExample(
            R.string.integration_example_tasker,
            R.string.integration_example_tasker_path,
            ControlExamples.taskerFields(packageName, secret),
        )
        FieldExample(
            R.string.integration_example_macrodroid,
            R.string.integration_example_macrodroid_path,
            ControlExamples.macroDroidFields(packageName, secret),
        )
    }
}

@Composable
private fun FieldExample(@StringRes title: Int, @StringRes path: Int, fields: List<ExampleField>) {
    Text(stringResource(title), style = MaterialTheme.typography.titleMedium)
    Text(stringResource(path), style = MaterialTheme.typography.bodyMedium)
    CodeBlock(fields.map { field -> "${stringResource(field.label)}: ${field.valueText()}" })
}

@Composable
private fun ExampleField.valueText(): String = valueRes?.let { stringResource(it) } ?: value

@Composable
private fun ResultList() {
    val timeoutSeconds = (ControlRequestHandler.TIMEOUT_MILLIS / MILLIS_PER_SECOND).toInt()
    Column(Modifier.padding(horizontal = BLOCK_INSET), verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING)) {
        ResultRow(ControlContract.RESULT_OK.toString(), stringResource(R.string.integration_result_ok))
        ResultRow(ControlContract.RESULT_BAD_REQUEST.toString(), stringResource(R.string.integration_result_bad_request))
        ResultRow(ControlContract.RESULT_DAEMON_ERROR.toString(), stringResource(R.string.integration_result_daemon_error))
        ResultRow(ControlContract.RESULT_UNAVAILABLE.toString(), stringResource(R.string.integration_result_unavailable))
        ResultRow(
            ControlContract.RESULT_TIMEOUT.toString(),
            pluralStringResource(R.plurals.integration_result_timeout, timeoutSeconds, timeoutSeconds),
        )
        ResultRow(ControlContract.RESULT_NONE.toString(), stringResource(R.string.integration_result_none))
    }
}

@Composable
private fun ResultRow(code: String, meaning: String) {
    Row {
        Text(code, Modifier.width(CODE_COLUMN_WIDTH).padding(end = BLOCK_SPACING), style = CodeTextStyle)
        Text(meaning, style = MaterialTheme.typography.bodyMedium)
    }
}
