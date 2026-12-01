package org.getmikan.satsuma.core.database

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import app.cash.turbine.test
import java.time.Duration
import java.time.Instant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.test.runTest
import org.getmikan.satsuma.core.database.overrides.ProfileOverrideEntity
import org.getmikan.satsuma.core.database.profile.ProfileEntity
import org.getmikan.satsuma.core.database.profile.ProfileSource
import org.getmikan.satsuma.core.database.profile.SubscriptionUsage
import org.getmikan.satsuma.core.database.profile.UpdateFailure
import org.getmikan.satsuma.core.database.selection.SelectedNodeEntity
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class SatsumaDatabaseTest {
    private lateinit var database: SatsumaDatabase
    private val now = Instant.parse("2026-12-01T10:00:00Z")

    private val subscription = ProfileEntity(
        id = "home-sub",
        name = "Home",
        source = ProfileSource.SUBSCRIPTION,
        subscriptionUrl = "https://panel.example/sub/token",
        autoUpdateHours = 12,
    )

    @BeforeTest
    fun setUp() {
        val context = ApplicationProvider.getApplicationContext<Context>()
        database = Room.inMemoryDatabaseBuilder(context, SatsumaDatabase::class.java).allowMainThreadQueries().build()
    }

    @AfterTest
    fun tearDown() {
        database.close()
    }

    @Test
    fun profilesAreObservedInNameOrder() = runTest {
        val profiles = database.profileDao()

        profiles.observeAll().test(timeout = FLOW_TIMEOUT) {
            assertEquals(emptyList(), awaitItem())
            profiles.upsert(subscription)
            assertEquals(listOf("Home"), awaitItem().map { it.name })
            profiles.upsert(ProfileEntity(id = "a-local", name = "a local", source = ProfileSource.LOCAL))
            assertEquals(listOf("a local", "Home"), awaitItem().map { it.name })
        }
    }

    @Test
    fun successStoresUsageAndClearsTheFailure() = runTest {
        val profiles = database.profileDao()
        profiles.upsert(subscription)
        profiles.recordFailure("home-sub", now, UpdateFailure.HTTP, "403")

        profiles.recordSuccess("home-sub", now.plusSeconds(60), upload = 1, download = 2, total = 10, expireAt = now.plusSeconds(86_400))

        val stored = profiles.get("home-sub")!!
        assertNull(stored.lastFailure)
        assertNull(stored.lastFailureDetail)
        assertEquals(now.plusSeconds(60), stored.lastSuccessAt)
        assertEquals(SubscriptionUsage(1, 2, 10, now.plusSeconds(86_400)), stored.usage)
    }

    @Test
    fun aSuccessWithoutUserinfoHasNoUsage() = runTest {
        val profiles = database.profileDao()
        profiles.upsert(subscription)

        profiles.recordSuccess("home-sub", now, upload = null, download = null, total = null, expireAt = null)

        assertNull(profiles.get("home-sub")!!.usage)
    }

    @Test
    fun dueSubscriptionsFollowTheirIntervalAfterAnyAttempt() = runTest {
        val profiles = database.profileDao()
        profiles.upsert(subscription)
        profiles.upsert(subscription.copy(id = "manual", autoUpdateHours = 0))
        profiles.upsert(ProfileEntity(id = "local", name = "Local", source = ProfileSource.LOCAL, autoUpdateHours = 12))

        assertEquals(listOf("home-sub"), profiles.dueForUpdate(now).map { it.id }, "never attempted")

        profiles.recordFailure("home-sub", now, UpdateFailure.NETWORK, null)
        assertEquals(emptyList(), profiles.dueForUpdate(now.plus(Duration.ofHours(11))))
        assertEquals(listOf("home-sub"), profiles.dueForUpdate(now.plus(Duration.ofHours(12))).map { it.id })
    }

    @Test
    fun deletingAProfileDropsItsSelectionsAndOverrides() = runTest {
        database.profileDao().upsert(subscription)
        database.selectedNodeDao().upsert(SelectedNodeEntity("home-sub", "Proxy", "nl-1"))
        database.selectedNodeDao().upsert(SelectedNodeEntity("home-sub", "Proxy", "de-1"))
        database.profileOverrideDao().upsert(ProfileOverrideEntity("home-sub", listOf("DOMAIN-SUFFIX,example.org,DIRECT")))

        assertEquals(listOf("de-1"), database.selectedNodeDao().forProfile("home-sub").map { it.nodeName }, "one node per group")
        assertEquals(listOf("DOMAIN-SUFFIX,example.org,DIRECT"), database.profileOverrideDao().get("home-sub")!!.prependRules)

        database.profileDao().delete("home-sub")

        assertEquals(emptyList(), database.selectedNodeDao().forProfile("home-sub"))
        assertNull(database.profileOverrideDao().get("home-sub"))
    }

    @Test
    fun missingRowsAreAddedWithoutTouchingKnownOnes() = runTest {
        val profiles = database.profileDao()
        profiles.upsert(subscription)

        profiles.insertMissing(
            listOf(
                ProfileEntity(id = "home-sub", name = "Renamed", source = ProfileSource.LOCAL),
                ProfileEntity(id = "webui", name = "From WebUI", source = ProfileSource.LOCAL),
            ),
        )

        assertEquals(ProfileSource.SUBSCRIPTION, profiles.get("home-sub")!!.source)
        assertEquals("From WebUI", profiles.get("webui")!!.name)
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
