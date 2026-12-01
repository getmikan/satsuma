package org.getmikan.satsuma.core.common.backoff

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.time.Duration.Companion.seconds

class BackoffPolicyTest {

    @Test
    fun delayDoublesUpToTheCap() {
        val policy = BackoffPolicy(initial = 1.seconds, max = 5.seconds)

        val delays = (1..6).map { policy.delayAfter(it).inWholeSeconds }

        assertEquals(listOf(1L, 2L, 4L, 5L, 5L, 5L), delays)
    }

    @Test
    fun hugeFailureCountsStayAtTheCap() {
        val policy = BackoffPolicy(initial = 1.seconds, max = 30.seconds)

        assertEquals(30.seconds, policy.delayAfter(Int.MAX_VALUE))
    }

    @Test
    fun invalidArgumentsAreRejected() {
        assertFailsWith<IllegalArgumentException> { BackoffPolicy(initial = 0.seconds, max = 1.seconds) }
        assertFailsWith<IllegalArgumentException> { BackoffPolicy(initial = 2.seconds, max = 1.seconds) }
        assertFailsWith<IllegalArgumentException> { BackoffPolicy.Reconnect.delayAfter(0) }
    }
}
