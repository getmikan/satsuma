package org.getmikan.satsuma.core.ipc.events

import java.net.HttpURLConnection
import java.time.DateTimeException
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request
import org.getmikan.satsuma.core.common.backoff.BackoffPolicy
import org.getmikan.satsuma.core.common.backoff.retryWithBackoff
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.http.webSocketMessages
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.ipc.DaemonRequests
import org.getmikan.satsuma.core.ipc.session.DaemonSession
import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.event.DaemonEvent

/** GET /events as a WebSocket (HTTP/1.1 upgrade, token in the Authorization header, never in the URL). */
internal class DaemonEventStream(
    private val session: DaemonSession,
    private val httpClient: OkHttpClient,
    private val json: Json,
    private val logger: Logger,
    private val backoff: BackoffPolicy,
    private val dispatchers: AppDispatchers,
) {
    /** Connects, decodes and reconnects off the collector's dispatcher. */
    fun events(types: Set<String>): Flow<DaemonEvent> = flow {
        val grant = session.awaitGrant()
        val messages = httpClient.webSocketMessages(request(grant, types)) { refusal ->
            if (refusal.code == HttpURLConnection.HTTP_UNAUTHORIZED) session.invalidate(grant)
        }
        emitAll(messages.mapNotNull(::decode))
    }.retryWithBackoff(backoff) { failure ->
        logger.warn(TAG, "event stream failed, reconnecting: ${failure.javaClass.simpleName}")
    }.flowOn(dispatchers.default)

    private fun request(grant: AuthGrant, types: Set<String>): Request {
        val url = DaemonRequests.url(grant, SatsumaContract.EVENTS_PATH)
            .apply { if (types.isNotEmpty()) addQueryParameter(TYPES_PARAM, types.sorted().joinToString(TYPES_SEPARATOR)) }
            .build()
        return DaemonRequests.authorized(url, grant).build()
    }

    // One unreadable message must not tear down the stream; its content may be sensitive, so only the fact is logged.
    private fun decode(text: String): DaemonEvent? = try {
        DaemonEvent.decode(json, text)
    } catch (e: IllegalArgumentException) {
        logger.warn(TAG, "skipped a malformed daemon event: ${e.javaClass.simpleName}")
        null
    } catch (e: DateTimeException) {
        logger.warn(TAG, "skipped a malformed daemon event: ${e.javaClass.simpleName}")
        null
    }

    private companion object {
        const val TAG = "DaemonEvents"
        const val TYPES_PARAM = "types"
        const val TYPES_SEPARATOR = ","
    }
}
