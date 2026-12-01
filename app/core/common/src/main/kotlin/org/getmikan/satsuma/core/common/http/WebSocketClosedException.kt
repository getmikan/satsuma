package org.getmikan.satsuma.core.common.http

/** The server closed a WebSocket with [code]; streams treat it like a failure and reconnect. */
class WebSocketClosedException(val code: Int) : Exception("WebSocket closed with code $code")
