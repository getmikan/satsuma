package org.getmikan.satsuma

import android.app.Application
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ProcessLifecycleOwner
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.citrus.di.citrusModule
import org.getmikan.satsuma.core.common.di.commonModule
import org.getmikan.satsuma.core.data.di.dataModule
import org.getmikan.satsuma.core.data.network.NetworkReporter
import org.getmikan.satsuma.core.data.profiles.SubscriptionUpdateScheduler
import org.getmikan.satsuma.core.data.proxies.SelectionRestorer
import org.getmikan.satsuma.core.database.di.databaseModule
import org.getmikan.satsuma.core.datastore.di.datastoreModule
import org.getmikan.satsuma.core.ipc.di.ipcModule
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.feature.apps.appsModule
import org.getmikan.satsuma.feature.automation.automationModule
import org.getmikan.satsuma.feature.dashboard.dashboardModule
import org.getmikan.satsuma.feature.integration.integrationModule
import org.getmikan.satsuma.feature.profiles.profilesModule
import org.getmikan.satsuma.feature.proxies.proxiesModule
import org.getmikan.satsuma.feature.settings.settingsModule
import org.getmikan.satsuma.feature.telemetry.telemetryModule
import org.koin.android.ext.android.get
import org.koin.android.ext.koin.androidContext
import org.koin.androidx.workmanager.koin.workManagerFactory
import org.koin.core.context.startKoin

class SatsumaApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@SatsumaApp)
            // Workers get their dependencies from Koin; the default WorkManager initializer is removed in the manifest.
            workManagerFactory()
            modules(
                commonModule,
                ipcModule,
                citrusModule,
                databaseModule,
                datastoreModule,
                dataModule,
                dashboardModule,
                proxiesModule,
                profilesModule,
                appsModule,
                telemetryModule,
                settingsModule,
                automationModule,
                integrationModule,
            )
        }
        get<SubscriptionUpdateScheduler>().schedule()
        runWhileVisible()
    }

    /**
     * Network reports, restoring node choices and reconnecting matter only while someone looks at
     * the app; in the background they would keep sockets and wake-ups alive for nothing.
     */
    private fun runWhileVisible() {
        val process = ProcessLifecycleOwner.get()
        process.lifecycleScope.launch {
            process.repeatOnLifecycle(Lifecycle.State.STARTED) {
                launch { get<NetworkReporter>().run() }
                launch { get<SelectionRestorer>().run() }
                get<SatsumaDaemonApi>().connect()
            }
        }
    }
}
