package org.getmikan.satsuma.core.ipc.rpc

import java.net.ConnectException

/** Nobody listens on the grant port: the daemon died, and its tokens with it. */
internal class DaemonNotListeningException(method: String, cause: ConnectException) :
    Exception("$method failed: satsumad is not listening", cause)
