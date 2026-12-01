package org.getmikan.satsuma.core.citrus.internal

import java.io.IOException
import java.net.HttpURLConnection
import kotlinx.coroutines.withContext
import kotlinx.serialization.KSerializer
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.getmikan.satsuma.core.citrus.CitrusApiException
import org.getmikan.satsuma.core.citrus.model.ControllerError
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.http.await

/** REST calls to the controller with the Bearer secret; one refresh of the credentials after a 401. */
internal class CitrusRest(
    private val session: CitrusSession,
    private val httpClient: OkHttpClient,
    private val json: Json,
    private val dispatchers: AppDispatchers,
) {
    /** A controller request: [segments] are escaped one by one, so proxy names may hold any character. */
    class Call(
        val method: String,
        val segments: List<String>,
        val query: Map<String, String> = emptyMap(),
        val jsonBody: String? = null,
    )

    suspend fun <T> get(segments: List<String>, serializer: KSerializer<T>, query: Map<String, String> = emptyMap()): T =
        exchange(Call(GET, segments, query)) { _, response -> decode(response, serializer) }

    /** For calls whose answer carries nothing the app needs (mostly 204). */
    suspend fun send(call: Call) {
        exchange(call) { _, _ -> }
    }

    /**
     * Runs [call]; [read] also gets the endpoint that answered, for follow-up requests such as
     * WebSockets. After any failure the next call asks satsumad for the controller again.
     */
    suspend fun <T> exchange(call: Call, read: (CitrusEndpoint, Response) -> T): T = withContext(dispatchers.io) {
        var endpoint = session.endpoint()
        try {
            val first = execute(endpoint, call)
            if (first.code != HttpURLConnection.HTTP_UNAUTHORIZED) return@withContext first.use { checked(endpoint, it, read) }
            first.close()
            endpoint = session.refreshAfter(endpoint)
            execute(endpoint, call).use { checked(endpoint, it, read) }
        } catch (e: CitrusApiException) {
            session.forget(endpoint)
            throw e
        }
    }

    fun <T> decode(response: Response, serializer: KSerializer<T>): T = try {
        json.decodeFromString(serializer, response.body.string())
    } catch (e: IllegalArgumentException) {
        throw CitrusApiException.Malformed("${response.request.url.encodedPath}: ${e.javaClass.simpleName}")
    }

    private suspend fun execute(endpoint: CitrusEndpoint, call: Call): Response = try {
        httpClient.newCall(request(endpoint, call)).await()
    } catch (e: IOException) {
        throw CitrusApiException.Unreachable(e)
    }

    private fun request(endpoint: CitrusEndpoint, call: Call): Request {
        val url = endpoint.baseUrl.newBuilder()
            .apply { call.segments.forEach(::addPathSegment) }
            .apply { call.query.toSortedMap().forEach { (name, value) -> addQueryParameter(name, value) } }
            .build()
        return Request.Builder()
            .url(url)
            .header(AUTHORIZATION, BEARER + endpoint.secret)
            .method(call.method, body(call))
            .build()
    }

    // OkHttp needs a body for PUT, PATCH and POST even when the controller expects none.
    private fun body(call: Call): RequestBody? = when {
        call.jsonBody != null -> call.jsonBody.toRequestBody(JSON_MEDIA_TYPE)
        call.method in METHODS_WITH_BODY -> EMPTY_BODY.toRequestBody(JSON_MEDIA_TYPE)
        else -> null
    }

    private fun <T> checked(endpoint: CitrusEndpoint, response: Response, read: (CitrusEndpoint, Response) -> T): T {
        if (!response.isSuccessful) throw CitrusApiException.Http(response.code, errorMessage(response))
        return try {
            read(endpoint, response)
        } catch (e: IOException) {
            throw CitrusApiException.Unreachable(e)
        }
    }

    private fun errorMessage(response: Response): String = try {
        json.decodeFromString(ControllerError.serializer(), response.body.string()).message
    } catch (e: IllegalArgumentException) {
        response.message
    } catch (e: IOException) {
        response.message
    }

    companion object {
        const val GET = "GET"
        const val PUT = "PUT"
        const val PATCH = "PATCH"
        const val POST = "POST"
        const val DELETE = "DELETE"

        private const val AUTHORIZATION = "Authorization"
        private const val BEARER = "Bearer "
        private const val EMPTY_BODY = ""
        private val METHODS_WITH_BODY = setOf(PUT, PATCH, POST)
        private val JSON_MEDIA_TYPE = "application/json".toMediaType()
    }
}
