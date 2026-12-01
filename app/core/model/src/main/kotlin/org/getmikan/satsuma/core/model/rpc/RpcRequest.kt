package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

/** A JSON-RPC 2.0 request; [params] is omitted for methods without params. */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class RpcRequest(
    @SerialName("jsonrpc")
    val jsonrpc: String = JSONRPC_VERSION,
    @SerialName("id")
    val id: Long,
    @SerialName("method")
    val method: String,
    @SerialName("params")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val params: JsonElement? = null,
) {
    companion object {
        const val JSONRPC_VERSION = "2.0"
    }
}
