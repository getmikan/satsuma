package org.getmikan.satsuma.feature.proxies

import org.koin.core.module.dsl.viewModelOf
import org.koin.dsl.module

val proxiesModule = module {
    viewModelOf(::ProxiesViewModel)
}
