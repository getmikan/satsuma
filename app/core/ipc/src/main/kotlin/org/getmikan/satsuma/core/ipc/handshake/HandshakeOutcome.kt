package org.getmikan.satsuma.core.ipc.handshake

import org.getmikan.satsuma.core.model.AuthGrant
import org.getmikan.satsuma.core.model.api.DaemonConnectionState

/** Result of one su auth-issue round. */
internal sealed interface HandshakeOutcome {
    class Granted(val grant: AuthGrant) : HandshakeOutcome

    /** No grant; [state] tells the UI why (no root, no module, daemon down, failure). */
    class Refused(val state: DaemonConnectionState) : HandshakeOutcome
}
