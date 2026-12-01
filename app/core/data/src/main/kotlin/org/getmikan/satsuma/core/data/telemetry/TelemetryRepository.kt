package org.getmikan.satsuma.core.data.telemetry

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.filter
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.scan
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.CitrusLogLevel
import org.getmikan.satsuma.core.citrus.model.CitrusLogMessage
import org.getmikan.satsuma.core.citrus.model.CitrusMemory
import org.getmikan.satsuma.core.citrus.model.CitrusRule
import org.getmikan.satsuma.core.citrus.model.CitrusStreamEvent
import org.getmikan.satsuma.core.citrus.model.CitrusTraffic
import org.getmikan.satsuma.core.citrus.model.CitrusVersion
import org.getmikan.satsuma.core.citrus.model.ConnectionsSnapshot
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.model.LogLine
import org.getmikan.satsuma.core.model.LogSource
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.event.DaemonEvent

/** Live numbers of the core and the logs of daemon and core. */
class TelemetryRepository(
    private val citrus: CitrusApiClient,
    private val api: SatsumaDaemonApi,
    private val daemon: DaemonRepository,
) {
    /** Speed once a second; the last [window] samples, oldest first. */
    fun trafficHistory(window: Int = DEFAULT_WINDOW): Flow<List<CitrusTraffic>> = citrus.traffic().recent(window)

    /** Memory once a second; the controller's first sample is always 0 and is dropped. */
    fun memoryHistory(window: Int = DEFAULT_WINDOW): Flow<List<CitrusMemory>> =
        citrus.memory().filter { it.inUse > 0 }.recent(window)

    fun connections(): Flow<ConnectionsSnapshot> = citrus.connections()

    suspend fun closeConnection(id: String) = citrus.closeConnection(id)

    suspend fun closeAllConnections() = citrus.closeAllConnections()

    suspend fun recentLogs(source: LogSource, limit: Int): List<LogLine> = api.tailLogs(source, limit)

    /** New daemon log lines as they are written. */
    fun daemonLogs(): Flow<LogLine> = daemon.events
        .filterIsInstance<DaemonEvent.Log>()
        .map { it.line }
        .filter { it.source == LogSource.DAEMON }

    fun citrusLogs(level: CitrusLogLevel): Flow<CitrusLogMessage> = citrus.logs(level)

    fun citrusEvents(): Flow<CitrusStreamEvent> = citrus.events()

    suspend fun rules(): List<CitrusRule> = citrus.rules()

    suspend fun coreVersion(): CitrusVersion = citrus.version()

    private fun <T> Flow<T>.recent(window: Int): Flow<List<T>> = scan(emptyList()) { samples, next -> (samples + next).takeLast(window) }

    companion object {
        /** One minute of samples. */
        const val DEFAULT_WINDOW = 60
    }
}
