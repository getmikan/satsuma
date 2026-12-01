package org.getmikan.satsuma.core.model.rpc

/** JSON-RPC error codes of proto/satsuma/v1/ipc_schema.json (x-errors). */
object RpcErrorCodes {
    const val PARSE_ERROR = -32700
    const val INVALID_REQUEST = -32600
    const val METHOD_NOT_FOUND = -32601
    const val INVALID_PARAMS = -32602
    const val INTERNAL_ERROR = -32603
    const val UNAUTHORIZED = -32001
    const val FORBIDDEN = -32002

    /** Stale settings revision; [RpcErrorData.revision] is the current one. */
    const val CONFLICT = -32010
    const val BUSY = -32011
    const val INVALID_STATE = -32012
    const val CITRUS_UNAVAILABLE = -32020

    /** citrus -t failed; [RpcErrorData.output] has its output. */
    const val CONFIG_INVALID = -32021
    const val NOT_FOUND = -32030
    const val UNSUPPORTED = -32040
}
