package org.getmikan.satsuma.core.ipc.di

import org.getmikan.satsuma.core.ipc.DaemonHttpClients
import org.getmikan.satsuma.core.ipc.SatsumaDaemonClient
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.koin.dsl.module

/** One daemon client per process: the grant of the handshake lives in it. Needs commonModule and a Logger. */
val ipcModule = module {
    single<SatsumaDaemonApi> {
        SatsumaDaemonClient(
            rootShell = get(),
            rpcHttpClient = DaemonHttpClients.rpc(),
            eventsHttpClient = DaemonHttpClients.events(),
            clock = get(),
            logger = get(),
            dispatchers = get(),
        )
    }
}
