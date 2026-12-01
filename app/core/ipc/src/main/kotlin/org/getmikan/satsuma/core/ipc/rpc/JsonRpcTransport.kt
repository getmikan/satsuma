package org.getmikan.satsuma.core.ipc.rpc

import java.io.IOException
import java.net.ConnectException
import java.net.HttpURLConnection
import java.time.DateTimeException
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.withContext
import kotlinx.serialization.KSerializer
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.http.await
import org.getmikan.satsuma.core.ipc.DaemonRequests
import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcRequest
import org.getmikan.satsuma.core.model.rpc.RpcResponse

/** One JSON-RPC request per HTTP request to POST /rpc; the token travels only in the Authorization header. */
internal class JsonRpcTransport(
    private val httpClient: OkHttpClient,
    private val json: Json,
    private val dispatchers: AppDispatchers,
) {
    private val ids = AtomicLong()

    /**
     * @throws RpcUnauthorizedException when the daemon refuses the token
     * @throws DaemonNotListeningException when nothing listens on the grant port
     * @throws SatsumaException.Rpc for daemon errors
     * @throws SatsumaException.Transport for other I/O failures and unreadable answers
     */
    suspend fun <T> call(grant: AuthGrant, method: String, params: JsonElement?, result: KSerializer<T>): T =
        withContext(dispatchers.io) {
            val id = ids.incrementAndGet()
            val request = request(grant, RpcRequest(id = id, method = method, params = params))
            try {
                httpClient.newCall(request).await().use { response -> decode(response, method, id, result) }
            } catch (e: ConnectException) {
                throw DaemonNotListeningException(method, e)
            } catch (e: IOException) {
                throw SatsumaException.Transport("$method failed: ${e.javaClass.simpleName}", e)
            }
        }

    private fun request(grant: AuthGrant, rpc: RpcRequest): Request {
        val url = DaemonRequests.url(grant, SatsumaContract.RPC_PATH).build()
        return DaemonRequests.authorized(url, grant)
            .post(json.encodeToString(RpcRequest.serializer(), rpc).toRequestBody(JSON_MEDIA_TYPE))
            .build()
    }

    private fun <T> decode(response: Response, method: String, id: Long, result: KSerializer<T>): T {
        if (response.code == HttpURLConnection.HTTP_UNAUTHORIZED) throw RpcUnauthorizedException()
        val rpc = readable("response to $method (HTTP ${response.code})") {
            json.decodeFromString(RpcResponse.serializer(), response.body.string())
        }
        rpc.error?.let { error ->
            if (error.code == RpcErrorCodes.UNAUTHORIZED) throw RpcUnauthorizedException()
            throw SatsumaException.Rpc(error.code, error.message, error.data)
        }
        if (rpc.id != id) throw SatsumaException.Transport("response to $method carries another id")
        val value = rpc.result ?: throw SatsumaException.Transport("response to $method has no result")
        return readable("result of $method") { json.decodeFromJsonElement(result, value) }
    }

    /**
     * Decoding failures (kotlinx: IllegalArgumentException, timestamps: DateTimeException) become
     * transport errors. The cause is left out on purpose: kotlinx quotes the input in its message,
     * and a payload can hold the Citrus secret or profile content.
     */
    private inline fun <T> readable(what: String, decode: () -> T): T = try {
        decode()
    } catch (e: IllegalArgumentException) {
        throw SatsumaException.Transport("malformed $what: ${e.javaClass.simpleName}")
    } catch (e: DateTimeException) {
        throw SatsumaException.Transport("malformed $what: ${e.javaClass.simpleName}")
    }

    private companion object {
        val JSON_MEDIA_TYPE = "application/json".toMediaType()
    }
}
