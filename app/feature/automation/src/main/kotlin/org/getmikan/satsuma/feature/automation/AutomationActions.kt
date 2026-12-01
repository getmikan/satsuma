package org.getmikan.satsuma.feature.automation

import org.getmikan.satsuma.core.model.HotspotPolicy
import org.getmikan.satsuma.core.model.TrustedWifi

/** Everything the screen can ask for; keeps the section composables free of the ViewModel. */
internal data class AutomationActions(
    val onAddCurrentNetwork: () -> Unit,
    val onRemoveNetwork: (TrustedWifi) -> Unit,
    val onRenameNetwork: (TrustedWifi, String) -> Unit,
    val onPauseOnTrustedWifi: (Boolean) -> Unit,
    val onHotspotPolicy: (HotspotPolicy) -> Unit,
    val onRejectDot853: (Boolean) -> Unit,
)
