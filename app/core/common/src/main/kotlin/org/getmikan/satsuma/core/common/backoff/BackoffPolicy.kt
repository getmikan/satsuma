package org.getmikan.satsuma.core.common.backoff

import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds

/** Delays between reconnect attempts: [initial], doubling after every failure up to [max]. */
data class BackoffPolicy(val initial: Duration, val max: Duration) {
    init {
        require(initial.isPositive()) { "initial delay must be positive" }
        require(max >= initial) { "max delay must not be below the initial one" }
    }

    /** Delay before the next attempt after [failures] consecutive failures (at least one). */
    fun delayAfter(failures: Int): Duration {
        require(failures >= 1) { "failures must be at least 1" }
        var delay = initial
        repeat(failures - 1) {
            delay *= GROWTH_FACTOR
            if (delay >= max) return max
        }
        return delay
    }

    companion object {
        private const val GROWTH_FACTOR = 2

        /** Long-lived streams of satsumad and Citrus: quick first retry, at most one attempt per 30 s. */
        val Reconnect = BackoffPolicy(initial = 1.seconds, max = 30.seconds)
    }
}
