package org.getmikan.satsuma.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import org.getmikan.satsuma.core.model.CongestionController
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.TunStack
import org.getmikan.satsuma.core.ui.component.SectionHeader

@Composable
internal fun TunSection(settings: Settings, viewModel: SettingsViewModel) {
    val tun = settings.tun
    Column {
        SectionHeader(stringResource(R.string.settings_section_tun))
        ChoiceRow(
            title = stringResource(R.string.settings_tun_stack),
            options = TunStack.entries,
            selected = tun.stack,
            label = { stringResource(it.labelRes()) },
            onSelect = { stack -> viewModel.edit { it.copy(tun = it.tun.copy(stack = stack)) } },
            summary = stringResource(R.string.settings_tun_stack_summary),
        )
        if (tun.stack == TunStack.MIPS) {
            ChoiceRow(
                title = stringResource(R.string.settings_tun_congestion),
                options = CongestionController.entries,
                selected = tun.congestionController,
                label = { stringResource(it.labelRes()) },
                onSelect = { controller -> viewModel.edit { it.copy(tun = it.tun.copy(congestionController = controller)) } },
            )
        }
    }
}

private fun TunStack.labelRes(): Int = when (this) {
    TunStack.MIXED -> R.string.settings_tun_stack_mixed
    TunStack.SYSTEM -> R.string.settings_tun_stack_system
    TunStack.GVISOR -> R.string.settings_tun_stack_gvisor
    TunStack.MIPS -> R.string.settings_tun_stack_mips
}

private fun CongestionController.labelRes(): Int = when (this) {
    CongestionController.BBR -> R.string.settings_congestion_bbr
    CongestionController.BBR3 -> R.string.settings_congestion_bbr3
    CongestionController.CUBIC -> R.string.settings_congestion_cubic
    CongestionController.RENO -> R.string.settings_congestion_reno
}
