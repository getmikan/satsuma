package org.getmikan.satsuma.core.ipc.rpc

/** The daemon refused the bearer token (HTTP 401, JSON-RPC -32001); the client re-handshakes once. */
internal class RpcUnauthorizedException : Exception("satsumad refused the token")
