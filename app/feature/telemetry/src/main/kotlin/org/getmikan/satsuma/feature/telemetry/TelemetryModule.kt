package org.getmikan.satsuma.feature.telemetry

import org.koin.core.module.dsl.viewModelOf
import org.koin.dsl.module

val telemetryModule = module {
    viewModelOf(::TelemetryViewModel)
}
