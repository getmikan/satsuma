package org.getmikan.satsuma.feature.telemetry

import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ListItem
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.ui.component.ErrorState
import org.getmikan.satsuma.core.ui.component.SkeletonList

/** The rules of the running profile in match order, with how often each matched. */
@Composable
internal fun RulesTab(state: TelemetryUiState, onRetry: () -> Unit) {
    if (!state.coreRunning) return CoreStopped()
    when (val rules = state.rules) {
        LoadState.Loading -> SkeletonList()
        is LoadState.Failed -> ErrorState(rules.error, onRetry)
        is LoadState.Ready -> LazyColumn {
            state.coreVersion?.let { version ->
                item(key = VERSION_KEY) { ListItem { Text(stringResource(R.string.telemetry_core_version, version.version, version.core)) } }
            }
            items(rules.value, key = { it.index }) { rule ->
                val hits = rule.extra?.hitCount ?: 0L
                ListItem(
                    overlineContent = { Text(stringResource(R.string.telemetry_rule_index, rule.index + 1)) },
                    supportingContent = {
                        Text(stringResource(R.string.telemetry_rule_target, rule.proxy, pluralStringResource(R.plurals.telemetry_rule_hits, hits.toPluralCount(), hits)))
                    },
                ) {
                    Text(stringResource(R.string.telemetry_rule_match, rule.type, rule.payload), maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
}

// Plural rules need an Int; larger counts only need the "many" form.
private fun Long.toPluralCount(): Int = coerceAtMost(Int.MAX_VALUE.toLong()).toInt()

private const val VERSION_KEY = "version"
