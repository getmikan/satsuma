package org.getmikan.satsuma.core.data.di

import androidx.work.WorkManager
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.ApplicationScope
import org.getmikan.satsuma.core.data.apps.AppsRepository
import org.getmikan.satsuma.core.data.apps.InstalledAppInfo
import org.getmikan.satsuma.core.data.apps.UserProfiles
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.log.LogcatLogger
import org.getmikan.satsuma.core.data.network.NetworkReporter
import org.getmikan.satsuma.core.data.profiles.ProfileRepository
import org.getmikan.satsuma.core.data.profiles.SubscriptionDownloader
import org.getmikan.satsuma.core.data.profiles.SubscriptionUpdateScheduler
import org.getmikan.satsuma.core.data.profiles.SubscriptionUpdateWorker
import org.getmikan.satsuma.core.data.proxies.ProxiesRepository
import org.getmikan.satsuma.core.data.proxies.SelectionRestorer
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.koin.android.ext.koin.androidContext
import org.koin.androidx.workmanager.dsl.workerOf
import org.koin.dsl.module

/** Needs commonModule, ipcModule, citrusModule and databaseModule; provides the Logger they use. */
val dataModule = module {
    single<Logger> { LogcatLogger() }
    single<CoroutineScope>(ApplicationScope) { CoroutineScope(SupervisorJob() + Dispatchers.Default) }
    single { DaemonRepository(api = get(), appScope = get(ApplicationScope), logger = get()) }
    single { SettingsRepository(api = get(), daemon = get(), appScope = get(ApplicationScope), logger = get()) }
    single { SubscriptionDownloader(SubscriptionDownloader.httpClient(), get()) }
    single {
        ProfileRepository(
            api = get(),
            daemon = get(),
            profileDao = get(),
            overrideDao = get(),
            downloader = get(),
            clock = get(),
            dispatchers = get(),
        )
    }
    single { SubscriptionUpdateScheduler(WorkManager.getInstance(androidContext())) }
    workerOf(::SubscriptionUpdateWorker)
    single { UserProfiles(androidContext()) }
    single { InstalledAppInfo(androidContext(), get(), get()) }
    single { AppsRepository(api = get(), appInfo = get(), userProfiles = get(), dispatchers = get()) }
    single {
        ProxiesRepository(
            citrus = get(),
            api = get(),
            daemon = get(),
            profileDao = get(),
            selections = get(),
            dispatchers = get(),
            logger = get(),
        )
    }
    single { SelectionRestorer(daemon = get(), proxies = get(), logger = get()) }
    single { TelemetryRepository(citrus = get(), api = get(), daemon = get()) }
    single { NetworkReporter(androidContext(), api = get(), logger = get()) }
}
