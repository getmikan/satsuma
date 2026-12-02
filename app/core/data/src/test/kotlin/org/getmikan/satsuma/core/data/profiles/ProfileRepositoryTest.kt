package org.getmikan.satsuma.core.data.profiles

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import app.cash.turbine.test
import java.net.InetAddress
import java.time.Clock
import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.ZoneOffset
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.Headers.Companion.headersOf
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.error.UserFacingException
import org.getmikan.satsuma.core.database.SatsumaDatabase
import org.getmikan.satsuma.core.database.profile.ProfileSource
import org.getmikan.satsuma.core.database.profile.UpdateFailure
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcErrorData
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class ProfileRepositoryTest {
    private val server = MockWebServer()
    private val api = FakeDaemonApi()
    private val clock = SteppingClock(Instant.parse("2026-12-01T10:00:00Z"))
    private lateinit var database: SatsumaDatabase

    /** A clock tests move forward by hand. */
    private class SteppingClock(var now: Instant) : Clock() {
        override fun getZone(): ZoneId = ZoneOffset.UTC

        override fun withZone(zone: ZoneId): Clock = this

        override fun instant(): Instant = now
    }

    @BeforeTest
    fun setUp() {
        server.start(InetAddress.getByName(LOOPBACK), 0)
        val context = ApplicationProvider.getApplicationContext<Context>()
        database = Room.inMemoryDatabaseBuilder(context, SatsumaDatabase::class.java).allowMainThreadQueries().build()
    }

    @AfterTest
    fun tearDown() {
        database.close()
        server.close()
    }

    private fun TestScope.repository() = ProfileRepository(
        api = api,
        daemon = DaemonRepository(api, backgroundScope, SilentLogger),
        profileDao = database.profileDao(),
        overrideDao = database.profileOverrideDao(),
        downloader = SubscriptionDownloader(SubscriptionDownloader.httpClient(), AppDispatchers(Dispatchers.IO, Dispatchers.Default)),
        clock = clock,
        dispatchers = AppDispatchers(Dispatchers.IO, Dispatchers.Default),
    )

    private fun enqueueProfile(content: String = "proxies: []\nrules:\n  - MATCH,DIRECT\n") {
        server.enqueue(
            MockResponse(
                headers = headersOf("subscription-userinfo", "upload=1; download=2; total=100", "profile-update-interval", "12"),
                body = content,
            ),
        )
    }

    /**
     * MockWebServer names its host by a reverse lookup: "localhost" on Linux, "127.0.0.1" on
     * Windows. The URL keeps the address the server listens on, so the host the profile is named
     * after is the same on every machine.
     */
    private fun subscriptionUrl(path: String = "/sub/secret-token") =
        server.url(path).newBuilder().host(LOOPBACK).build().toString()

    @Test
    fun aNewSubscriptionKeepsItsSourceIntervalAndQuota() = runTest {
        enqueueProfile()

        val info = repository().addSubscription(subscriptionUrl(), name = "", autoUpdateHours = null)

        val row = assertNotNull(database.profileDao().get(info.id))
        assertEquals(ProfileSource.SUBSCRIPTION, row.source)
        assertEquals(LOOPBACK, info.name, "no name and no file name: the host")
        assertEquals(12, row.autoUpdateHours, "the panel's interval")
        assertEquals(100L, row.usage?.total)
        assertEquals(clock.now, row.lastSuccessAt)
    }

    @Test
    fun theListShowsTheHostButNeverTheUrl() = runTest {
        enqueueProfile()
        val repository = repository()
        repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 6)

        repository.profiles().test(timeout = FLOW_TIMEOUT) {
            val subscription = assertNotNull(awaitItem().single().subscription)
            assertEquals(LOOPBACK, subscription.host)
            assertEquals(6, subscription.autoUpdateHours)
            assertTrue("secret-token" !in subscription.toString())
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun aFailedUpdateIsRecordedWithItsReason() = runTest {
        enqueueProfile()
        val repository = repository()
        val info = repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 6)
        server.enqueue(MockResponse(code = 403, body = "expired"))

        assertFailsWith<UserFacingException> { repository.updateSubscription(info.id) }

        val row = assertNotNull(database.profileDao().get(info.id))
        assertEquals(UpdateFailure.HTTP, row.lastFailure)
        repository.profiles().test(timeout = FLOW_TIMEOUT) {
            assertEquals(AppError.DownloadHttp(403), awaitItem().single().subscription?.lastError)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun citrusOutputOfARejectedUpdateIsKept() = runTest {
        enqueueProfile()
        val repository = repository()
        val info = repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 6)
        enqueueProfile("broken: [")
        api.failures["putProfile"] = SatsumaException.Rpc(RpcErrorCodes.CONFIG_INVALID, "config_invalid", RpcErrorData(output = "line 1: bad"))

        assertFailsWith<SatsumaException.Rpc> { repository.updateSubscription(info.id) }

        val row = assertNotNull(database.profileDao().get(info.id))
        assertEquals(UpdateFailure.INVALID_PROFILE, row.lastFailure)
        assertEquals("line 1: bad", row.lastFailureDetail)
    }

    @Test
    fun overridesArePutBackAfterEveryUpdate() = runTest {
        enqueueProfile()
        val repository = repository()
        val info = repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 6)

        repository.setOverrides(info.id, listOf("DOMAIN-SUFFIX,bank.example,DIRECT"))
        assertTrue("bank.example" in api.profiles.getValue(info.id).content)

        enqueueProfile("proxies: []\nrules:\n  - MATCH,Proxy\n")
        repository.updateSubscription(info.id)

        val content = api.profiles.getValue(info.id).content
        assertTrue("bank.example" in content && "MATCH,Proxy" in content)
    }

    @Test
    fun theSweepUpdatesDueSubscriptionsAndForgetsDeletedOnes() = runTest {
        val repository = repository()
        enqueueProfile()
        val kept = repository.addSubscription(subscriptionUrl("/kept"), name = "Kept", autoUpdateHours = 24)
        enqueueProfile()
        val deleted = repository.addSubscription(subscriptionUrl("/deleted"), name = "Deleted", autoUpdateHours = 24)
        repository.setOverrides(deleted.id, listOf("DOMAIN-SUFFIX,bank.example,DIRECT"))
        api.profiles.remove(deleted.id)
        clock.now = clock.now.plus(Duration.ofHours(25))
        enqueueProfile()
        enqueueProfile()

        repository.updateDueSubscriptions()

        assertTrue(deleted.id !in api.profiles, "a profile deleted elsewhere is not created again")
        assertNull(database.profileDao().get(deleted.id))
        assertNull(database.profileOverrideDao().get(deleted.id))
        assertEquals(clock.now, database.profileDao().get(kept.id)?.lastSuccessAt)
    }

    @Test
    fun updatingAProfileDeletedElsewhereForgetsItsRow() = runTest {
        enqueueProfile()
        val repository = repository()
        val info = repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 6)
        api.profiles.remove(info.id)
        enqueueProfile()

        val error = assertFailsWith<SatsumaException.Rpc> { repository.updateSubscription(info.id) }

        assertEquals(RpcErrorCodes.NOT_FOUND, error.code)
        assertNull(database.profileDao().get(info.id))
        assertTrue(info.id !in api.profiles)
    }

    @Test
    fun theSweepStopsWhileTheDaemonIsUnavailable() = runTest {
        val repository = repository()
        enqueueProfile()
        val info = repository.addSubscription(subscriptionUrl(), name = "Home", autoUpdateHours = 1)
        clock.now = clock.now.plus(Duration.ofHours(2))
        enqueueProfile()
        api.failures["putProfile"] = SatsumaException.Unavailable(DaemonConnectionState.NoRoot)

        repository.updateDueSubscriptions()

        assertNull(database.profileDao().get(info.id)?.lastFailure, "no failure is recorded for a missing daemon")
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds

private const val LOOPBACK = "127.0.0.1"
