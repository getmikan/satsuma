package org.getmikan.satsuma.core.citrus.internal

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.serialization.KSerializer
import kotlinx.serialization.json.Json
import okhttp3.HttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import org.getmikan.satsuma.core.citrus.model.WsTicket
import org.getmikan.satsuma.core.citrus.model.WsTicketRequest
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.backoff.retryWithBackoff
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.http.webSocketMessages
import org.getmikan.satsuma.core.common.log.Logger

/**
 * Controller WebSockets. Every connection asks POST /auth/ws-ticket for a fresh one-time ticket
 * bound to the exact path and query; the secret never appears in a URL.
 */
internal class CitrusSockets(
    private val session: CitrusSession,
    private val rest: CitrusRest,
    private val socketClient: OkHttpClient,
    private val json: Json,
    private val logger: Logger,
    private val backoff: BackoffPolicy,
    private val dispatchers: AppDispatchers,
) {
    /** Tickets, sockets and decoding run off the collector's dispatcher. */
    fun <T> stream(path: String, query: Map<String, String>, serializer: KSerializer<T>): Flow<T> = flow {
        val ticketed = issueTicket(path, query)
        val messages = socketClient.webSocketMessages(Request.Builder().url(ticketed.url).build())
            // The socket failed or was closed: Citrus may have restarted with a new secret, its port
            // briefly free for any app, so the next connection asks satsumad for the controller again.
            .catch { failure ->
                session.forget(ticketed.endpoint)
                throw failure
            }
        emitAll(messages.mapNotNull { decode(it, serializer) })
    }.retryWithBackoff(backoff) { failure ->
        logger.warn(TAG, "Citrus $path stream failed, reconnecting: ${failure.javaClass.simpleName}")
    }.flowOn(dispatchers.default)

    /** The socket URL with a fresh ticket, and the endpoint that issued it. */
    private class Ticketed(val endpoint: CitrusEndpoint, val url: HttpUrl)

    private suspend fun issueTicket(path: String, query: Map<String, String>): Ticketed {
        val body = json.encodeToString(WsTicketRequest.serializer(), WsTicketRequest(target(path, query)))
        val call = CitrusRest.Call(CitrusRest.POST, TICKET_SEGMENTS, jsonBody = body)
        return rest.exchange(call) { endpoint, response ->
            val ticket = rest.decode(response, WsTicket.serializer()).ticket
            Ticketed(endpoint, socketUrl(endpoint.baseUrl, path, query).newBuilder().addQueryParameter(TICKET_PARAM, ticket).build())
        }
    }

    /** Path and query exactly as the socket will ask for them; keys sorted like Go's url.Values.Encode. */
    private fun target(path: String, query: Map<String, String>): String {
        val url = socketUrl(HttpUrl.Builder().scheme(HTTP).host(PLACEHOLDER_HOST).build(), path, query)
        return url.encodedPath + (url.encodedQuery?.let { "?$it" } ?: "")
    }

    private fun socketUrl(base: HttpUrl, path: String, query: Map<String, String>): HttpUrl = base.newBuilder()
        .encodedPath(path)
        .apply { query.toSortedMap().forEach { (name, value) -> addQueryParameter(name, value) } }
        .build()

    // A single unreadable message is skipped; its content is not logged.
    private fun <T> decode(text: String, serializer: KSerializer<T>): T? = try {
        json.decodeFromString(serializer, text)
    } catch (e: IllegalArgumentException) {
        logger.warn(TAG, "skipped a malformed Citrus message: ${e.javaClass.simpleName}")
        null
    }

    private companion object {
        const val TAG = "CitrusStreams"
        const val HTTP = "http"
        const val PLACEHOLDER_HOST = "localhost"
        const val TICKET_PARAM = "ticket"
        val TICKET_SEGMENTS = listOf("auth", "ws-ticket")
    }
}
