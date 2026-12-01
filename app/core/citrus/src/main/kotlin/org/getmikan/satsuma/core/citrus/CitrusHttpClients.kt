package org.getmikan.satsuma.core.citrus

import java.net.Proxy
import java.time.Duration
import okhttp3.OkHttpClient
import okhttp3.Protocol

/** OkHttp clients of the loopback Citrus controller; a system HTTP proxy must never see the secret. */
object CitrusHttpClients {
    private val CONNECT_TIMEOUT: Duration = Duration.ofSeconds(5)
    private val WRITE_TIMEOUT: Duration = Duration.ofSeconds(15)

    /** Group delay tests wait for the slowest member; provider updates download from the internet. */
    private val READ_TIMEOUT: Duration = Duration.ofSeconds(60)
    private val CALL_TIMEOUT: Duration = Duration.ofSeconds(90)
    private val PING_INTERVAL: Duration = Duration.ofSeconds(30)

    fun rest(): OkHttpClient = OkHttpClient.Builder()
        .protocols(listOf(Protocol.HTTP_1_1))
        .proxy(Proxy.NO_PROXY)
        .connectTimeout(CONNECT_TIMEOUT)
        .writeTimeout(WRITE_TIMEOUT)
        .readTimeout(READ_TIMEOUT)
        .callTimeout(CALL_TIMEOUT)
        .build()

    /** Streams stay open: no read timeout, pings find a controller that went away. */
    fun sockets(): OkHttpClient = OkHttpClient.Builder()
        .protocols(listOf(Protocol.HTTP_1_1))
        .proxy(Proxy.NO_PROXY)
        .connectTimeout(CONNECT_TIMEOUT)
        .writeTimeout(WRITE_TIMEOUT)
        .readTimeout(Duration.ZERO)
        .pingInterval(PING_INTERVAL)
        .build()
}
