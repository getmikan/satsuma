package org.getmikan.satsuma.core.common.backoff

import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.retryWhen

/**
 * Collects the upstream again after any failure, waiting by [policy] between attempts. The failure
 * count lives in each collection and starts over once an element arrives, so a stream that worked
 * for a while reconnects quickly. Cancellation of the collector is not retried: retryWhen rethrows it.
 */
fun <T> Flow<T>.retryWithBackoff(policy: BackoffPolicy, onFailure: (Throwable) -> Unit = {}): Flow<T> {
    val upstream = this
    return flow {
        var failures = 0
        val attempts = upstream
            .onEach { failures = 0 }
            .retryWhen { cause, _ ->
                onFailure(cause)
                failures++
                delay(policy.delayAfter(failures))
                true
            }
        emitAll(attempts)
    }
}
