package org.getmikan.satsuma.core.model.rpc

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Optional details of an [RpcError]. */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class RpcErrorData(
    /** Names the offending field or the cause. */
    @SerialName("reason")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val reason: String? = null,
    /** Current settings revision for [RpcErrorCodes.CONFLICT]. */
    @SerialName("revision")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val revision: Long? = null,
    /** citrus -t output for [RpcErrorCodes.CONFIG_INVALID]. */
    @SerialName("output")
    @EncodeDefault(EncodeDefault.Mode.NEVER)
    val output: String? = null,
)
