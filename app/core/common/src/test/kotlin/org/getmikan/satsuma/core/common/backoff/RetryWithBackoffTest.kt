package org.getmikan.satsuma.core.common.backoff

import app.cash.turbine.test
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.test.currentTime
import kotlinx.coroutines.test.runTest

@OptIn(ExperimentalCoroutinesApi::class)
class RetryWithBackoffTest {
    private val policy = BackoffPolicy(initial = 1.seconds, max = 8.seconds)

    @Test
    fun failedUpstreamIsCollectedAgainAfterTheBackoff() = runTest {
        var attempts = 0
        val failures = mutableListOf<String>()
        val upstream = flow {
            attempts++
            check(attempts > 2) { "attempt $attempts fails" }
            emit(attempts)
        }

        upstream.retryWithBackoff(policy) { failures += it.message.orEmpty() }.test {
            assertEquals(3, awaitItem())
            awaitComplete()
        }

        assertEquals(listOf("attempt 1 fails", "attempt 2 fails"), failures)
        assertEquals(3_000L, currentTime, "waited 1 s and then 2 s")
    }

    @Test
    fun anElementResetsTheDelay() = runTest {
        var attempts = 0
        val upstream = flow {
            attempts++
            if (attempts == 3) emit(attempts)
            if (attempts < 5) error("attempt $attempts fails")
            emit(attempts)
        }

        upstream.retryWithBackoff(policy).test {
            assertEquals(3, awaitItem())
            assertEquals(5, awaitItem())
            awaitComplete()
        }

        // 1 s + 2 s before the element of attempt 3, then 1 s + 2 s again instead of 4 s + 8 s.
        assertEquals(6_000L, currentTime)
    }

    @Test
    fun eachCollectionCountsItsOwnFailures() = runTest {
        var attempts = 0
        val retried = flow {
            attempts++
            check(attempts % 2 == 0) { "odd attempts fail" }
            emit(attempts)
        }.retryWithBackoff(policy)

        retried.test {
            awaitItem()
            awaitComplete()
        }
        val firstRun = currentTime
        retried.test {
            awaitItem()
            awaitComplete()
        }

        assertEquals(firstRun * 2, currentTime, "the second collection starts from the initial delay")
    }
}
