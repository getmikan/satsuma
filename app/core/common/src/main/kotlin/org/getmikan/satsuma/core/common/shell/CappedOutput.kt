package org.getmikan.satsuma.core.common.shell

import java.io.ByteArrayOutputStream
import java.io.InputStream

/**
 * Reads only what a pipe already holds, so draining never blocks. Keeps the first [limit] bytes
 * and discards the rest: the writer must never stall on a full pipe.
 */
internal class CappedOutput(private val stream: InputStream, private val limit: Int) {
    private val kept = ByteArrayOutputStream()
    private val chunk = ByteArray(CHUNK_BYTES)

    fun drain() {
        while (true) {
            val available = stream.available()
            if (available <= 0) return
            val read = stream.read(chunk, 0, minOf(available, chunk.size))
            if (read <= 0) return
            val room = limit - kept.size()
            if (room > 0) kept.write(chunk, 0, minOf(read, room))
        }
    }

    // toString(Charset) is Java 10, missing on Android 12; the byte copy works everywhere.
    fun text(): String = String(kept.toByteArray(), Charsets.UTF_8)

    private companion object {
        const val CHUNK_BYTES = 8 * 1024
    }
}
