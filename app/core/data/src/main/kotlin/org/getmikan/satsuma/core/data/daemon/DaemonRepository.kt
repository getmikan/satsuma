package org.getmikan.satsuma.core.data.daemon

import java.time.Instant
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.merge
import kotlinx.coroutines.flow.onSubscription
import kotlinx.coroutines.flow.scan
import kotlinx.coroutines.flow.shareIn
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.transform
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.backoff.retryWithBackoff
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.NetworkSnapshot
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.event.DaemonEvent

/** The daemon as the screens see it: connection, live status and one shared event socket. */
@OptIn(ExperimentalCoroutinesApi::class)
class DaemonRepository(
    private val api: SatsumaDaemonApi,
    private val appScope: CoroutineScope,
    private val logger: Logger,
) {
    val connection: StateFlow<DaemonConnectionState> = api.connection

    /** One socket for every screen, open while anyone listens and a few seconds after. */
    val events: SharedFlow<DaemonEvent> = api.events().shareIn(appScope, SharingStarted.WhileSubscribed(KEEP_ALIVE_MS))

    private val replies = MutableSharedFlow<DaemonStatus>(extraBufferCapacity = 1, onBufferOverflow = BufferOverflow.DROP_OLDEST)

    /** The latest status while connected: read on every (re)connection, then kept fresh by events and replies. */
    val status: StateFlow<DaemonStatus?> = whileConnected { liveStatus() }
        .stateIn(appScope, SharingStarted.WhileSubscribed(KEEP_ALIVE_MS), null)

    /** The network the daemon is on while connected (Wi-Fi, hotspot, Private DNS), kept fresh by network.changed. */
    val network: StateFlow<NetworkSnapshot?> = whileConnected { liveNetwork() }
        .stateIn(appScope, SharingStarted.WhileSubscribed(KEEP_ALIVE_MS), null)

    /** Explicit (re)connect, for example from the retry button of a connection screen. */
    fun connect() {
        appScope.launch { api.connect() }
    }

    suspend fun start(): DaemonStatus = api.startProxy().also(replies::tryEmit)

    suspend fun stop(): DaemonStatus = api.stopProxy().also(replies::tryEmit)

    suspend fun restart(): DaemonStatus = api.restartProxy().also(replies::tryEmit)

    suspend fun flushDns() = api.flushDns()

    suspend fun closeAllConnections() = api.closeAllConnections()

    /** Runs [live] while the daemon is connected and emits null otherwise. */
    fun <T> whileConnected(live: () -> Flow<T>): Flow<T?> = connection
        .map { it is DaemonConnectionState.Connected }
        .distinctUntilChanged()
        .flatMapLatest { connected -> if (connected) live() else flowOf(null) }

    /**
     * A daemon value kept fresh by the shared socket: [read] when collection starts and again after
     * the daemon dropped events this socket read too slowly (one may have held a change); in between,
     * whatever [pick] finds in the events.
     */
    fun <T : Any> live(read: suspend () -> T, pick: (DaemonEvent) -> T?): Flow<T> = events
        .onSubscription { emit(CATCH_UP) }
        .transform { event -> if (event is DaemonEvent.EventsDropped) emit(read()) else pick(event)?.let { emit(it) } }

    private fun liveStatus(): Flow<DaemonStatus> = merge(
        events.onSubscription { emit(CATCH_UP) },
        replies.map { DaemonEvent.StatusChanged(SYNTHETIC_EVENT_TIME, it) },
    )
        .map { event -> if (event is DaemonEvent.EventsDropped) DaemonEvent.StatusChanged(SYNTHETIC_EVENT_TIME, api.status()) else event }
        .scan(null, ::fold)
        .filterNotNull()
        .distinctUntilChanged()
        .retryWithBackoff(BackoffPolicy.Reconnect) { failure ->
            logger.warn(TAG, "status stream failed: ${failure.javaClass.simpleName}")
        }

    private fun liveNetwork(): Flow<NetworkSnapshot> = live({ api.networkSnapshot() }) { (it as? DaemonEvent.NetworkChanged)?.snapshot }
        .retryWithBackoff(BackoffPolicy.Reconnect) { failure ->
            logger.warn(TAG, "network stream failed: ${failure.javaClass.simpleName}")
        }

    private fun fold(status: DaemonStatus?, event: DaemonEvent): DaemonStatus? = when (event) {
        is DaemonEvent.StatusChanged -> event.status
        is DaemonEvent.GuardChanged -> status?.copy(guard = event.guard)
        else -> status
    }

    private companion object {
        const val TAG = "DaemonRepository"

        /** Replies and reads are wrapped as events; their time is never read. */
        val SYNTHETIC_EVENT_TIME: Instant = Instant.EPOCH

        /** Starts every live value with a read, as if events had been dropped before it. */
        val CATCH_UP = DaemonEvent.EventsDropped(SYNTHETIC_EVENT_TIME, 0)
        const val KEEP_ALIVE_MS = 5_000L
    }
}
