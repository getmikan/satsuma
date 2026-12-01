package org.getmikan.satsuma.feature.automation

import org.koin.core.module.Module
import org.koin.core.module.dsl.viewModel
import org.koin.dsl.module

/** Needs SatsumaDaemonApi, DaemonRepository and SettingsRepository from the app's data layer. */
val automationModule: Module = module {
    viewModel { AutomationViewModel(api = get(), daemon = get(), settings = get()) }
}
