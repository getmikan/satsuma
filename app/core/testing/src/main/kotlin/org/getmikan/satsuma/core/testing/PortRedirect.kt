package org.getmikan.satsuma.core.testing

import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.SocketAddress
import javax.net.SocketFactory
import okhttp3.OkHttpClient

/**
 * Sends every connection to [listeningPort] on the host it was meant for. The app talks to satsumad and
 * Citrus only below 1024, where a test cannot listen; through this, a client built for the
 * contract's ports reaches a MockWebServer while its URLs keep the real port.
 */
class PortRedirect(private val listeningPort: Int) : SocketFactory() {
    override fun createSocket(): Socket = RedirectedSocket()

    override fun createSocket(host: String, port: Int): Socket = connected(InetSocketAddress(host, port))

    override fun createSocket(host: String, port: Int, localHost: InetAddress, localPort: Int): Socket =
        connected(InetSocketAddress(host, port), InetSocketAddress(localHost, localPort))

    override fun createSocket(host: InetAddress, port: Int): Socket = connected(InetSocketAddress(host, port))

    override fun createSocket(address: InetAddress, port: Int, localAddress: InetAddress, localPort: Int): Socket =
        connected(InetSocketAddress(address, port), InetSocketAddress(localAddress, localPort))

    private fun connected(target: InetSocketAddress, local: InetSocketAddress? = null): Socket =
        RedirectedSocket().apply {
            local?.let(::bind)
            connect(target)
        }

    private inner class RedirectedSocket : Socket() {
        override fun connect(endpoint: SocketAddress, timeout: Int) {
            val target = endpoint as InetSocketAddress
            // Socket has a port property of its own (0 until connected), so the field gets its own name.
            super.connect(InetSocketAddress(target.address, listeningPort), timeout)
        }
    }
}

/** This client with every connection sent to [port] (see [PortRedirect]). */
fun OkHttpClient.redirectedTo(port: Int): OkHttpClient = newBuilder().socketFactory(PortRedirect(port)).build()
