package org.getmikan.satsuma.core.common.dispatch

import kotlinx.coroutines.CoroutineDispatcher

/** Dispatchers are injected so tests can run everything on one test dispatcher. */
class AppDispatchers(
    /** Blocking I/O: processes, sockets, files, PackageManager. */
    val io: CoroutineDispatcher,
    /** CPU work: decoding, sorting and filtering large lists. */
    val default: CoroutineDispatcher,
)
