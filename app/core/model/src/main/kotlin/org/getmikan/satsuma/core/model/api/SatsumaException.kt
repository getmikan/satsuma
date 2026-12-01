package org.getmikan.satsuma.core.model.api

import org.getmikan.satsuma.core.model.rpc.RpcErrorData

/** Failures of [SatsumaDaemonApi] calls. */
sealed class SatsumaException(message: String, cause: Throwable? = null) : Exception(message, cause) {
    /** The daemon answered with a JSON-RPC error; codes are in RpcErrorCodes. */
    class Rpc(val code: Int, message: String, val data: RpcErrorData?) : SatsumaException(message)

    /** No usable connection: no root, no module, daemon down or handshake failed. */
    class Unavailable(val state: DaemonConnectionState) : SatsumaException("satsumad unavailable: $state")

    /** The transport failed (I/O, protocol, malformed response). */
    class Transport(message: String, cause: Throwable? = null) : SatsumaException(message, cause)
}
