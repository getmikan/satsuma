package org.getmikan.satsuma.feature.automation

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material3.ButtonGroupDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.ToggleButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import org.getmikan.satsuma.core.model.HotspotInfo
import org.getmikan.satsuma.core.model.HotspotPolicy
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.ui.component.CodeTextStyle
import org.getmikan.satsuma.core.ui.component.SectionHeader
import org.getmikan.satsuma.core.ui.component.StatusChip
import org.getmikan.satsuma.core.ui.component.StatusTone

internal fun LazyListScope.hotspotSection(state: AutomationUiState, settings: Settings, actions: AutomationActions) {
    item(key = "hotspot_header") {
        SectionHeader(stringResource(R.string.automation_hotspot_title), summary = stringResource(R.string.automation_hotspot_hint))
    }
    item(key = "hotspot_policy") {
        PolicyButtons(selected = settings.hotspot.policy, enabled = !state.saving, onSelect = actions.onHotspotPolicy)
    }
    item(key = "hotspot_live") {
        HotspotLive(state.network?.hotspot ?: HotspotInfo())
    }
}

/** A connected button group: one choice of two, read out as radio buttons. */
@Composable
private fun PolicyButtons(selected: HotspotPolicy, enabled: Boolean, onSelect: (HotspotPolicy) -> Unit) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = BLOCK_INSET).selectableGroup(),
        horizontalArrangement = Arrangement.spacedBy(ButtonGroupDefaults.ConnectedSpaceBetween),
    ) {
        POLICY_OPTIONS.forEachIndexed { index, (policy, label) ->
            ToggleButton(
                checked = selected == policy,
                onCheckedChange = { onSelect(policy) },
                modifier = Modifier.weight(1f).semantics { role = Role.RadioButton },
                enabled = enabled,
                shapes = if (index == 0) {
                    ButtonGroupDefaults.connectedLeadingButtonShapes()
                } else {
                    ButtonGroupDefaults.connectedTrailingButtonShapes()
                },
            ) {
                Text(stringResource(label))
            }
        }
    }
}

@Composable
private fun HotspotLive(hotspot: HotspotInfo) {
    Column(
        Modifier.padding(horizontal = BLOCK_INSET, vertical = BLOCK_SPACING),
        verticalArrangement = Arrangement.spacedBy(BLOCK_SPACING / 2),
    ) {
        if (hotspot.active) {
            StatusChip(stringResource(R.string.automation_hotspot_active), StatusTone.POSITIVE)
        } else {
            StatusChip(stringResource(R.string.automation_hotspot_inactive), StatusTone.NEUTRAL)
        }
        if (hotspot.ifaces.isNotEmpty()) {
            Text(stringResource(R.string.automation_hotspot_ifaces), style = MaterialTheme.typography.labelMedium)
            hotspot.ifaces.forEach { Text(it, style = CodeTextStyle) }
        }
        if (hotspot.cidrs.isNotEmpty()) {
            Text(stringResource(R.string.automation_hotspot_cidrs), style = MaterialTheme.typography.labelMedium)
            hotspot.cidrs.forEach { Text(it, style = CodeTextStyle) }
        }
    }
}

/** Policy and the string resource of its button. */
private val POLICY_OPTIONS: List<Pair<HotspotPolicy, Int>> = listOf(
    HotspotPolicy.BYPASS to R.string.automation_hotspot_bypass,
    HotspotPolicy.PROXY to R.string.automation_hotspot_proxy,
)
