package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** The error member of a JSON-RPC response; codes are in [RpcErrorCodes]. */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class RpcError(
    @SerialName("code")
    val code: Int,
    @SerialName("message")
    val message: String,
    @SerialName("data")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val data: RpcErrorData? = null,
)
