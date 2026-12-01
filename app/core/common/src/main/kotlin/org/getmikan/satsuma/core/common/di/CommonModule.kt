package org.getmikan.satsuma.core.common.di

import java.time.Clock
import kotlinx.coroutines.Dispatchers
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.shell.RootShell
import org.getmikan.satsuma.core.common.shell.SuRootShell
import org.koin.dsl.module

/** Platform-free building blocks; the app adds the Android [org.getmikan.satsuma.core.common.log.Logger]. */
val commonModule = module {
    single { AppDispatchers(io = Dispatchers.IO, default = Dispatchers.Default) }
    single<Clock> { Clock.systemUTC() }
    single<RootShell> { SuRootShell(dispatchers = get()) }
}
