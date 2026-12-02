package org.getmikan.satsuma.feature.proxies

import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.ExpandLess
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material.icons.outlined.Speed
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.ExperimentalMaterial3ExpressiveApi
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LoadingIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import org.getmikan.satsuma.core.citrus.model.ChainHealth
import org.getmikan.satsuma.core.citrus.model.GroupKind
import org.getmikan.satsuma.core.data.proxies.ProxyGroup
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone

/** A group: its type, the node in use, a delay test, and its members (or hops of a chain) when expanded. */
@OptIn(ExperimentalMaterial3ExpressiveApi::class)
@Composable
internal fun GroupCard(group: ProxyGroup, busy: Boolean, health: ChainHealth?, onSelect: (String) -> Unit, onTest: (() -> Unit)?) {
    var expanded by rememberSaveable(group.name) { mutableStateOf(false) }
    ElevatedCard(Modifier.fillMaxWidth().animateContentSize()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(group.name, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(
                        group.now?.let { stringResource(R.string.proxies_now, it) } ?: stringResource(group.kind.labelRes()),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                StatusChip(stringResource(group.kind.labelRes()), StatusTone.NEUTRAL)
                if (busy) {
                    LoadingIndicator(Modifier.size(40.dp))
                } else if (onTest != null) {
                    IconButton(onClick = onTest) { Icon(Icons.Outlined.Speed, stringResource(R.string.proxies_test, group.name)) }
                }
                IconButton(onClick = { expanded = !expanded }) {
                    Icon(
                        if (expanded) Icons.Outlined.ExpandLess else Icons.Outlined.ExpandMore,
                        stringResource(if (expanded) R.string.proxies_collapse else R.string.proxies_expand),
                    )
                }
            }
            if (group.kind == GroupKind.CHAIN) ChainHops(group, health)
            // A stopped core keeps only a selector's choice (it takes it when it starts).
            if (expanded) Members(group, enabled = !busy && (onTest != null || group.kind == GroupKind.SELECTOR), onSelect = onSelect)
        }
    }
}

@Composable
private fun Members(group: ProxyGroup, enabled: Boolean, onSelect: (String) -> Unit) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        group.members.forEach { member ->
            NodeChip(
                member = member,
                selected = member.name == group.now,
                enabled = enabled && group.kind.selectable,
                onClick = { onSelect(member.name) },
            )
        }
    }
}

internal fun GroupKind.labelRes(): Int = when (this) {
    GroupKind.SELECTOR -> R.string.proxies_kind_selector
    GroupKind.URL_TEST -> R.string.proxies_kind_url_test
    GroupKind.FALLBACK -> R.string.proxies_kind_fallback
    GroupKind.LOAD_BALANCE -> R.string.proxies_kind_load_balance
    GroupKind.CHAIN -> R.string.proxies_kind_chain
}
