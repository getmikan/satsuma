package org.getmikan.satsuma.core.data.error

import org.getmikan.satsuma.core.citrus.CitrusApiException
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.common.state.LoadState
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes

/** The [AppError] of a failure users can act on, or null for bugs and cancellation, which must propagate. */
fun Throwable.toAppError(): AppError? = when (this) {
    is SatsumaException.Rpc -> rpcError(this)
    is SatsumaException.Unavailable -> AppError.Unavailable(state)
    is SatsumaException.Transport -> AppError.DaemonUnreachable
    is CitrusApiException.Http -> AppError.Citrus(status, serverMessage)
    is CitrusApiException -> AppError.CitrusUnreachable
    is UserFacingException -> error
    else -> null
}

/**
 * Runs [block]; a failure users can act on goes to [onFailure] and yields null. Anything else
 * (a bug, cancellation) keeps propagating, so nothing is swallowed silently.
 */
inline fun <T> attempt(onFailure: (AppError) -> Unit, block: () -> T): T? = try {
    block()
} catch (e: Exception) {
    onFailure(e.toAppError() ?: throw e)
    null
}

/** [block]'s value as Ready, or its user-facing failure as Failed; bugs and cancellation propagate. */
inline fun <T> loadState(block: () -> T): LoadState<T> = try {
    LoadState.Ready(block())
} catch (e: Exception) {
    LoadState.Failed(e.toAppError() ?: throw e)
}

private fun rpcError(e: SatsumaException.Rpc): AppError {
    val reason = e.data?.reason.orEmpty()
    return when (e.code) {
        RpcErrorCodes.CONFLICT -> AppError.Conflict
        RpcErrorCodes.BUSY -> AppError.Busy
        RpcErrorCodes.INVALID_STATE -> AppError.InvalidState(reason)
        RpcErrorCodes.INVALID_PARAMS -> AppError.InvalidParams(reason)
        RpcErrorCodes.CONFIG_INVALID -> AppError.ConfigInvalid(e.data?.output.orEmpty())
        RpcErrorCodes.NOT_FOUND -> AppError.NotFound
        RpcErrorCodes.UNSUPPORTED -> AppError.Unsupported(reason)
        RpcErrorCodes.CITRUS_UNAVAILABLE -> AppError.CitrusUnavailable
        else -> AppError.Daemon(e.code, e.message.orEmpty())
    }
}
