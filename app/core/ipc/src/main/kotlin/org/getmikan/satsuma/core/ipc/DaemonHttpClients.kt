package org.getmikan.satsuma.core.ipc

import java.net.Proxy
import java.time.Duration
import okhttp3.OkHttpClient
import okhttp3.Protocol

/** OkHttp clients of the loopback app channel; a system HTTP proxy must never see the token. */
object DaemonHttpClients {
    private val CONNECT_TIMEOUT: Duration = Duration.ofSeconds(5)
    private val WRITE_TIMEOUT: Duration = Duration.ofSeconds(30)

    /** proxy.start and profiles.put wait for Citrus (start, citrus -t), so calls get a long budget. */
    private val RPC_READ_TIMEOUT: Duration = Duration.ofSeconds(90)
    private val RPC_CALL_TIMEOUT: Duration = Duration.ofSeconds(120)

    /** The daemon pings every 30 s; our own pings find a daemon that died without closing the socket. */
    private val EVENTS_PING_INTERVAL: Duration = Duration.ofSeconds(30)

    /** JSON-RPC over h2c with prior knowledge, as satsumad serves it. */
    fun rpc(): OkHttpClient = OkHttpClient.Builder()
        .protocols(listOf(Protocol.H2_PRIOR_KNOWLEDGE))
        .proxy(Proxy.NO_PROXY)
        .connectTimeout(CONNECT_TIMEOUT)
        .writeTimeout(WRITE_TIMEOUT)
        .readTimeout(RPC_READ_TIMEOUT)
        .callTimeout(RPC_CALL_TIMEOUT)
        .build()

    /** The /events WebSocket: an HTTP/1.1 upgrade that stays open, so no read timeout. */
    fun events(): OkHttpClient = OkHttpClient.Builder()
        .protocols(listOf(Protocol.HTTP_1_1))
        .proxy(Proxy.NO_PROXY)
        .connectTimeout(CONNECT_TIMEOUT)
        .writeTimeout(WRITE_TIMEOUT)
        .readTimeout(Duration.ZERO)
        .pingInterval(EVENTS_PING_INTERVAL)
        .build()
}
