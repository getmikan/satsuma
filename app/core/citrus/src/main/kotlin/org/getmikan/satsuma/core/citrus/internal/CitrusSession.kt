package org.getmikan.satsuma.core.citrus.internal

import java.util.concurrent.atomic.AtomicReference
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/**
 * Controller credentials from satsumad, kept in memory only. After a failed call they are asked
 * for again: a restarted core has a new secret, and its old port may briefly belong to another app.
 */
internal class CitrusSession(private val daemon: SatsumaDaemonApi) {
    private val lock = Mutex()
    private val cached = AtomicReference<CitrusEndpoint?>()

    suspend fun endpoint(): CitrusEndpoint = cached.get() ?: lock.withLock { cached.get() ?: fetch() }

    /** The controller refused [stale]: Citrus restarted with a new secret, unless another caller already refreshed. */
    suspend fun refreshAfter(stale: CitrusEndpoint): CitrusEndpoint = lock.withLock {
        forget(stale)
        cached.get() ?: fetch()
    }

    /** A call with [stale] failed; the next one asks satsumad again, unless another caller already did. */
    fun forget(stale: CitrusEndpoint) {
        cached.compareAndSet(stale, null)
    }

    private suspend fun fetch(): CitrusEndpoint = CitrusEndpoint.from(daemon.citrusCredentials()).also(cached::set)
}
