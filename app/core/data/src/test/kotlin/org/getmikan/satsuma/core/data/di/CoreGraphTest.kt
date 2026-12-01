package org.getmikan.satsuma.core.data.di

import android.content.Context
import androidx.test.core.app.ApplicationProvider
import androidx.work.testing.WorkManagerTestInitHelper
import kotlin.reflect.KClass
import kotlin.test.AfterTest
import kotlin.test.Test
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.di.citrusModule
import org.getmikan.satsuma.core.common.di.commonModule
import org.getmikan.satsuma.core.data.apps.AppsRepository
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.network.NetworkReporter
import org.getmikan.satsuma.core.data.profiles.ProfileRepository
import org.getmikan.satsuma.core.data.profiles.SubscriptionUpdateScheduler
import org.getmikan.satsuma.core.data.proxies.ProxiesRepository
import org.getmikan.satsuma.core.data.proxies.SelectionRestorer
import org.getmikan.satsuma.core.data.settings.SettingsRepository
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.getmikan.satsuma.core.database.di.databaseModule
import org.getmikan.satsuma.core.datastore.AppLanguageSwitcher
import org.getmikan.satsuma.core.datastore.AppPreferencesStore
import org.getmikan.satsuma.core.datastore.di.datastoreModule
import org.getmikan.satsuma.core.ipc.di.ipcModule
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.junit.runner.RunWith
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin
import org.koin.core.context.stopKoin
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** Every core definition the screens and the app ask for can be built from the core modules alone. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class CoreGraphTest {
    @AfterTest
    fun tearDown() {
        stopKoin()
    }

    @Test
    fun theCoreModulesResolveEveryRepository() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        WorkManagerTestInitHelper.initializeTestWorkManager(context)
        val koin = startKoin {
            androidContext(context)
            modules(commonModule, ipcModule, citrusModule, databaseModule, datastoreModule, dataModule)
        }.koin

        val needed: List<KClass<*>> = listOf(
            SatsumaDaemonApi::class,
            CitrusApiClient::class,
            DaemonRepository::class,
            SettingsRepository::class,
            ProfileRepository::class,
            SubscriptionUpdateScheduler::class,
            AppsRepository::class,
            ProxiesRepository::class,
            SelectionRestorer::class,
            TelemetryRepository::class,
            NetworkReporter::class,
            AppPreferencesStore::class,
            AppLanguageSwitcher::class,
        )
        needed.forEach { type -> koin.get<Any>(type) }
    }
}
