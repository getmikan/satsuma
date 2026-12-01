package org.getmikan.satsuma.feature.settings

import org.getmikan.satsuma.feature.settings.zashboard.ZashboardViewModel
import org.koin.core.module.dsl.viewModelOf
import org.koin.dsl.module

val settingsModule = module {
    viewModelOf(::SettingsViewModel)
    viewModelOf(::ZashboardViewModel)
}
