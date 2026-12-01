package org.getmikan.satsuma.core.data.settings

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.backoff.retryWithBackoff
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.model.Settings
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes

/** The daemon settings and their compare-and-swap updates. */
class SettingsRepository(
    private val api: SatsumaDaemonApi,
    private val daemon: DaemonRepository,
    appScope: CoroutineScope,
    private val logger: Logger,
) {
    private val saved = MutableSharedFlow<Settings>(extraBufferCapacity = 1, onBufferOverflow = BufferOverflow.DROP_OLDEST)

    // Our own saves never wait for other writes of this app: they would only trade conflicts.
    private val writeLock = Mutex()

    /** Read on every (re)connection, then kept fresh by settings.changed and by our saves (newest revision wins). */
    val settings: StateFlow<Settings?> = daemon.whileConnected { liveSettings() }
        .stateIn(appScope, SharingStarted.WhileSubscribed(KEEP_ALIVE_MS), null)

    /**
     * Applies [transform] with compare-and-swap on the revision. After a CONFLICT (someone saved in
     * between) it re-reads the settings and runs [transform] again, at most [MAX_ATTEMPTS] times.
     */
    suspend fun update(transform: (Settings) -> Settings): Settings = writeLock.withLock {
        var current = settings.value ?: api.settings()
        repeat(MAX_ATTEMPTS - 1) {
            try {
                return@withLock write(current, transform)
            } catch (e: SatsumaException.Rpc) {
                if (e.code != RpcErrorCodes.CONFLICT) throw e
                current = api.settings()
            }
        }
        write(current, transform)
    }

    private suspend fun write(current: Settings, transform: (Settings) -> Settings): Settings {
        val wanted = transform(current).copy(revision = current.revision)
        if (wanted == current) return current
        return api.updateSettings(wanted).also(saved::tryEmit)
    }

    private fun liveSettings(): Flow<Settings> = merge(
        daemon.live({ api.settings() }) { (it as? DaemonEvent.SettingsChanged)?.settings },
        saved,
    )
        .scan(null) { newest: Settings?, next: Settings -> if (newest == null || next.revision >= newest.revision) next else newest }
        .filterNotNull()
        .retryWithBackoff(BackoffPolicy.Reconnect) { failure ->
            logger.warn(TAG, "settings stream failed: ${failure.javaClass.simpleName}")
        }

    private companion object {
        const val TAG = "SettingsRepository"
        const val KEEP_ALIVE_MS = 5_000L
        const val MAX_ATTEMPTS = 3
    }
}
