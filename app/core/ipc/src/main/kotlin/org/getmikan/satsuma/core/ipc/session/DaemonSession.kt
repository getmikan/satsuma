package org.getmikan.satsuma.core.ipc.session

import java.time.Clock
import java.time.Duration
import java.util.concurrent.atomic.AtomicReference
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.getmikan.satsuma.core.ipc.handshake.AuthHandshake
import org.getmikan.satsuma.core.ipc.handshake.HandshakeOutcome
import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaException

/** The grant of this process and the connection state derived from it. The token never leaves memory. */
internal class DaemonSession(
    private val handshake: AuthHandshake,
    private val clock: Clock,
) {
    private val mutableState = MutableStateFlow<DaemonConnectionState>(DaemonConnectionState.Disconnected)
    val state: StateFlow<DaemonConnectionState> = mutableState.asStateFlow()

    private val grant = AtomicReference<AuthGrant?>(null)

    // One su prompt at a time: concurrent callers wait for the same handshake.
    private val handshakeLock = Mutex()

    /** Explicit (re)connect: handshakes unless a usable grant exists, whatever the last outcome was. */
    suspend fun connect() {
        handshakeLock.withLock {
            if (usableGrant() == null) runHandshake()
        }
    }

    /**
     * The grant for one call. Handshakes on demand only when nothing was tried yet or the grant was
     * dropped or expired; after a refusal (no root, no module, daemon down) it fails fast until
     * [connect] is called, so polling screens never pile up su prompts.
     */
    suspend fun grantForCall(): AuthGrant {
        usableGrant()?.let { return it }
        return handshakeLock.withLock {
            usableGrant() ?: run {
                if (state.value.allowsHandshakeOnDemand()) runHandshake()
                usableGrant() ?: throw SatsumaException.Unavailable(state.value)
            }
        }
    }

    /** For long-lived streams: waits through refusals until the connection comes back. */
    suspend fun awaitGrant(): AuthGrant {
        while (true) {
            try {
                return grantForCall()
            } catch (e: SatsumaException.Unavailable) {
                state.first { it.allowsHandshakeOnDemand() }
            }
        }
    }

    /** Drops [rejected] after a 401 or a refused connection, so the next call handshakes again. */
    fun invalidate(rejected: AuthGrant) {
        if (grant.compareAndSet(rejected, null)) mutableState.value = DaemonConnectionState.Disconnected
    }

    /** The daemon refuses even a fresh grant: stop handshaking until the user retries. */
    fun fail(rejected: AuthGrant, message: String) {
        if (grant.compareAndSet(rejected, null)) mutableState.value = DaemonConnectionState.Failed(message)
    }

    private suspend fun runHandshake() {
        val previous = state.value
        mutableState.value = DaemonConnectionState.Connecting
        var outcome: HandshakeOutcome? = null
        try {
            outcome = handshake.run()
        } finally {
            // A cancelled handshake leaves no "connecting" state behind.
            mutableState.value = outcome?.let(::apply) ?: previous
        }
    }

    private fun apply(outcome: HandshakeOutcome): DaemonConnectionState = when (outcome) {
        is HandshakeOutcome.Granted -> {
            grant.set(outcome.grant)
            DaemonConnectionState.Connected(outcome.grant.port, outcome.grant.expiresAt)
        }
        is HandshakeOutcome.Refused -> {
            grant.set(null)
            outcome.state
        }
    }

    private fun usableGrant(): AuthGrant? =
        grant.get()?.takeIf { it.expiresAt.isAfter(clock.instant().plus(EXPIRY_MARGIN)) }

    private fun DaemonConnectionState.allowsHandshakeOnDemand(): Boolean =
        this is DaemonConnectionState.Disconnected || this is DaemonConnectionState.Connected

    private companion object {
        /** Renew a little before the daemon expires the token. */
        val EXPIRY_MARGIN: Duration = Duration.ofMinutes(5)
    }
}
