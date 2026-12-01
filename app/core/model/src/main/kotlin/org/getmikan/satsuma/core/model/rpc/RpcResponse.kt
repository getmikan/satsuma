package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

/** A JSON-RPC 2.0 response: exactly one of [result] and [error] is present. */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class RpcResponse(
    @SerialName("jsonrpc")
    val jsonrpc: String = RpcRequest.JSONRPC_VERSION,
    /** Null when the daemon refused the request before reading it (for example unauthorized). */
    @SerialName("id")
    val id: Long? = null,
    @SerialName("result")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val result: JsonElement? = null,
    @SerialName("error")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val error: RpcError? = null,
)
