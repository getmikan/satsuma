package org.getmikan.satsuma.feature.profiles

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import java.time.Clock
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.profiles.ProfileRepository
import org.getmikan.satsuma.core.data.profiles.SubscriptionDownloader
import org.getmikan.satsuma.core.database.SatsumaDatabase
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger

/** A profile repository over [api] and an in-memory database, as the view models get it in the app. */
class ProfilesTestEnvironment(val api: FakeDaemonApi, scope: CoroutineScope) {
    val database: SatsumaDatabase = Room.inMemoryDatabaseBuilder(
        ApplicationProvider.getApplicationContext<Context>(),
        SatsumaDatabase::class.java,
    ).allowMainThreadQueries().build()

    val dispatchers = AppDispatchers(Dispatchers.IO, Dispatchers.Default)
    val daemon = DaemonRepository(api, scope, SilentLogger)
    val repository = ProfileRepository(
        api = api,
        daemon = daemon,
        profileDao = database.profileDao(),
        overrideDao = database.profileOverrideDao(),
        downloader = SubscriptionDownloader(SubscriptionDownloader.httpClient(), dispatchers),
        clock = Clock.systemUTC(),
        dispatchers = dispatchers,
    )
}
