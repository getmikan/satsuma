package org.getmikan.satsuma.feature.integration

import org.getmikan.satsuma.feature.integration.control.ControlApiSwitch
import org.getmikan.satsuma.feature.integration.control.ControlRequestHandler
import org.getmikan.satsuma.feature.integration.control.ControlSecretStore
import org.koin.android.ext.koin.androidContext
import org.koin.core.module.Module
import org.koin.core.module.dsl.viewModel
import org.koin.dsl.module

/**
 * Needs the app's data layer: SatsumaDaemonApi, DaemonRepository, the Logger and the application
 * scope that Intent API commands and tile clicks finish in.
 */
val integrationModule: Module = module {
    single { ControlSecretStore.create(androidContext(), logger = get()) }
    single { ControlApiSwitch(androidContext()) }
    single { ControlRequestHandler(api = get(), apiSwitch = get(), secrets = get(), logger = get()) }
    viewModel { IntegrationViewModel(apiSwitch = get(), secrets = get(), logger = get()) }
}
