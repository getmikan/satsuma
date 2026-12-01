package org.getmikan.satsuma.core.citrus.di

import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.CitrusHttpClients
import org.koin.dsl.module

/** Needs ipcModule (SatsumaDaemonApi), commonModule and a Logger. */
val citrusModule = module {
    single {
        CitrusApiClient(
            daemon = get(),
            httpClient = CitrusHttpClients.rest(),
            socketClient = CitrusHttpClients.sockets(),
            dispatchers = get(),
            logger = get(),
        )
    }
}
