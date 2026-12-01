package org.getmikan.satsuma.core.citrus

import java.net.HttpURLConnection
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.flow.Flow
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import org.getmikan.satsuma.core.citrus.internal.CitrusRest
import org.getmikan.satsuma.core.citrus.internal.CitrusSession
import org.getmikan.satsuma.core.citrus.internal.CitrusSockets
import org.getmikan.satsuma.core.citrus.model.CitrusConfig
import org.getmikan.satsuma.core.citrus.model.CitrusLogLevel
import org.getmikan.satsuma.core.citrus.model.CitrusLogMessage
import org.getmikan.satsuma.core.citrus.model.CitrusMemory
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.CitrusProvider
import org.getmikan.satsuma.core.citrus.model.CitrusProviders
import org.getmikan.satsuma.core.citrus.model.CitrusProxies
import org.getmikan.satsuma.core.citrus.model.CitrusProxy
import org.getmikan.satsuma.core.citrus.model.CitrusRule
import org.getmikan.satsuma.core.citrus.model.CitrusRules
import org.getmikan.satsuma.core.citrus.model.CitrusStreamEvent
import org.getmikan.satsuma.core.citrus.model.CitrusTraffic
import org.getmikan.satsuma.core.citrus.model.CitrusVersion
import org.getmikan.satsuma.core.citrus.model.ConnectionsSnapshot
import org.getmikan.satsuma.core.citrus.model.ModePatch
import org.getmikan.satsuma.core.citrus.model.ProxyDelay
import org.getmikan.satsuma.core.citrus.model.SelectProxyRequest
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/**
 * The Clash API of the Citrus controller, with credentials from satsumad ([SatsumaDaemonApi.citrusCredentials]).
 * REST calls throw [CitrusApiException] (or SatsumaException while fetching credentials); streams reconnect
 * with backoff while collected and request a fresh WebSocket ticket for every connection. After any failed
 * call or connection the credentials are asked for again instead of reusing the cached ones. Main-safe.
 */
class CitrusApiClient(
    daemon: SatsumaDaemonApi,
    httpClient: OkHttpClient,
    socketClient: OkHttpClient,
    dispatchers: AppDispatchers,
    logger: Logger,
    reconnect: BackoffPolicy = BackoffPolicy.Reconnect,
) {
    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        explicitNulls = false
    }
    private val session = CitrusSession(daemon)
    private val rest = CitrusRest(session, httpClient, json, dispatchers)
    private val sockets = CitrusSockets(session, rest, socketClient, json, logger, reconnect, dispatchers)

    suspend fun version(): CitrusVersion = rest.get(listOf(VERSION), CitrusVersion.serializer())

    /** Every proxy and group by name. */
    suspend fun proxies(): Map<String, CitrusProxy> = rest.get(listOf(PROXIES), CitrusProxies.serializer()).proxies

    /** Picks [name] in a Selector (or pins it in URLTest and Fallback). */
    suspend fun selectProxy(group: String, name: String) {
        val body = json.encodeToString(SelectProxyRequest.serializer(), SelectProxyRequest(name))
        rest.send(CitrusRest.Call(CitrusRest.PUT, listOf(PROXIES, group), jsonBody = body))
    }

    /** Delay of one proxy in milliseconds; null when the test failed or timed out. */
    suspend fun proxyDelay(name: String, testUrl: String, timeout: Duration = DEFAULT_DELAY_TIMEOUT): Int? = try {
        rest.get(listOf(PROXIES, name, DELAY), ProxyDelay.serializer(), delayQuery(testUrl, timeout)).delay
    } catch (e: CitrusApiException.Http) {
        if (e.status !in FAILED_TEST_STATUSES) throw e
        null
    }

    /** Delays of every member of [group] that answered; the controller answers 504 when none did. */
    suspend fun groupDelay(group: String, testUrl: String, timeout: Duration = DEFAULT_DELAY_TIMEOUT): Map<String, Int> = try {
        rest.get(listOf(GROUP, group, DELAY), DELAY_MAP, delayQuery(testUrl, timeout))
    } catch (e: CitrusApiException.Http) {
        if (e.status != HttpURLConnection.HTTP_GATEWAY_TIMEOUT) throw e
        emptyMap()
    }

    suspend fun proxyProviders(): Map<String, CitrusProvider> =
        rest.get(listOf(PROVIDERS, PROXIES), CitrusProviders.serializer()).providers

    /** Downloads the provider again (HTTP) or re-reads its file. */
    suspend fun updateProxyProvider(name: String) {
        rest.send(CitrusRest.Call(CitrusRest.PUT, listOf(PROVIDERS, PROXIES, name)))
    }

    /** Starts a delay test of every proxy of the provider; results arrive in the proxies. */
    suspend fun healthCheckProxyProvider(name: String) {
        rest.send(CitrusRest.Call(CitrusRest.GET, listOf(PROVIDERS, PROXIES, name, HEALTH_CHECK)))
    }

    suspend fun closeConnection(id: String) {
        rest.send(CitrusRest.Call(CitrusRest.DELETE, listOf(CONNECTIONS, id)))
    }

    suspend fun closeAllConnections() {
        rest.send(CitrusRest.Call(CitrusRest.DELETE, listOf(CONNECTIONS)))
    }

    suspend fun rules(): List<CitrusRule> = rest.get(listOf(RULES), CitrusRules.serializer()).rules

    suspend fun config(): CitrusConfig = rest.get(listOf(CONFIGS), CitrusConfig.serializer())

    suspend fun setMode(mode: CitrusMode) {
        val body = json.encodeToString(ModePatch.serializer(), ModePatch(mode))
        rest.send(CitrusRest.Call(CitrusRest.PATCH, listOf(CONFIGS), jsonBody = body))
    }

    /** Speed once a second. */
    fun traffic(): Flow<CitrusTraffic> = sockets.stream(TRAFFIC_PATH, emptyMap(), CitrusTraffic.serializer())

    /** Memory of the core once a second; the first message is always 0. */
    fun memory(): Flow<CitrusMemory> = sockets.stream(MEMORY_PATH, emptyMap(), CitrusMemory.serializer())

    fun logs(level: CitrusLogLevel): Flow<CitrusLogMessage> =
        sockets.stream(LOGS_PATH, mapOf(LEVEL_PARAM to level.wireName), CitrusLogMessage.serializer())

    fun connections(interval: Duration = DEFAULT_CONNECTIONS_INTERVAL): Flow<ConnectionsSnapshot> = sockets.stream(
        CONNECTIONS_PATH,
        mapOf(INTERVAL_PARAM to interval.inWholeMilliseconds.toString()),
        ConnectionsSnapshot.serializer(),
    )

    /** Core events; empty [types] means all of them. */
    fun events(types: Set<String> = emptySet()): Flow<CitrusStreamEvent> {
        val query = if (types.isEmpty()) emptyMap() else mapOf(TYPES_PARAM to types.sorted().joinToString(TYPES_SEPARATOR))
        return sockets.stream(EVENTS_PATH, query, CitrusStreamEvent.serializer())
    }

    private fun delayQuery(testUrl: String, timeout: Duration): Map<String, String> =
        mapOf(URL_PARAM to testUrl, TIMEOUT_PARAM to timeout.inWholeMilliseconds.coerceAtMost(MAX_DELAY_TIMEOUT_MS).toString())

    companion object {
        /** The test URL Citrus uses when a group sets none. */
        const val DEFAULT_TEST_URL = "https://www.gstatic.com/generate_204"
        val DEFAULT_DELAY_TIMEOUT = 5.seconds

        private val DEFAULT_CONNECTIONS_INTERVAL = 1.seconds

        /** The controller parses the proxy test timeout as int16 milliseconds. */
        private const val MAX_DELAY_TIMEOUT_MS = 32_767L
        private val FAILED_TEST_STATUSES = setOf(HttpURLConnection.HTTP_GATEWAY_TIMEOUT, HttpURLConnection.HTTP_UNAVAILABLE)
        private val DELAY_MAP = MapSerializer(String.serializer(), Int.serializer())

        private const val VERSION = "version"
        private const val PROXIES = "proxies"
        private const val GROUP = "group"
        private const val DELAY = "delay"
        private const val PROVIDERS = "providers"
        private const val HEALTH_CHECK = "healthcheck"
        private const val CONNECTIONS = "connections"
        private const val RULES = "rules"
        private const val CONFIGS = "configs"

        private const val TRAFFIC_PATH = "/traffic"
        private const val MEMORY_PATH = "/memory"
        private const val LOGS_PATH = "/logs"
        private const val CONNECTIONS_PATH = "/connections"
        private const val EVENTS_PATH = "/events"

        private const val URL_PARAM = "url"
        private const val TIMEOUT_PARAM = "timeout"
        private const val LEVEL_PARAM = "level"
        private const val INTERVAL_PARAM = "interval"
        private const val TYPES_PARAM = "types"
        private const val TYPES_SEPARATOR = ","
    }
}
