package org.getmikan.satsuma.core.common.http

import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.channels.trySendBlocking
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.buffer
import kotlinx.coroutines.flow.callbackFlow
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener

private const val NORMAL_CLOSURE = 1000
private const val BUFFERED_MESSAGES = 256

/**
 * Text messages of one WebSocket. The flow fails when the socket fails or the server closes it
 * ([WebSocketClosedException]), so callers reconnect with retryWithBackoff; cancelling the
 * collection cancels the socket. [onRefused] sees the HTTP answer of a refused upgrade, such as 401.
 */
fun OkHttpClient.webSocketMessages(request: Request, onRefused: (Response) -> Unit = {}): Flow<String> = callbackFlow {
    val listener = object : WebSocketListener() {
        override fun onMessage(webSocket: WebSocket, text: String) {
            // Blocking hands backpressure to the socket instead of buffering without bound.
            trySendBlocking(text)
        }

        // The server is going away: answer its close and end the stream now instead of waiting for
        // the connection to be released, so the caller reconnects without a delay.
        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            webSocket.close(NORMAL_CLOSURE, null)
            close(WebSocketClosedException(code))
        }

        override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
            close(WebSocketClosedException(code))
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            response?.let(onRefused)
            close(t)
        }
    }
    val socket = newWebSocket(request, listener)
    awaitClose { socket.cancel() }
}.buffer(BUFFERED_MESSAGES)
