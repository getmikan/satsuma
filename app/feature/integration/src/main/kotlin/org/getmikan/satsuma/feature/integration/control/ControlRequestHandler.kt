package org.getmikan.satsuma.feature.integration.control

import kotlinx.coroutines.withTimeoutOrNull
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.feature.integration.proxyEngaged
import org.getmikan.satsuma.feature.integration.wireName

/**
 * Decides and runs one Intent API request. The order of the checks is the security boundary:
 * the API switch, then the secret, and only then anything the caller chose. Wrong secrets are
 * not counted: nobody guesses 256 random bits, and a lockout would let any app on the phone shut
 * out the user's own automations.
 */
class ControlRequestHandler(
    private val api: SatsumaDaemonApi,
    private val apiSwitch: ControlApiSwitch,
    private val secrets: ControlSecretStore,
    private val logger: Logger,
) {
    suspend fun handle(request: ControlRequest?): ControlDecision {
        val decision = decide(request)
        when (decision) {
            is ControlDecision.Ignored -> logger.warn(TAG, "ignored (${decision.reason.name.lowercase()})")
            is ControlDecision.Replied -> logger.info(TAG, "${decision.code} ${decision.data}")
        }
        return decision
    }

    private suspend fun decide(request: ControlRequest?): ControlDecision {
        if (!apiSwitch.isEnabled()) return ControlDecision.Ignored(IgnoreReason.DISABLED)
        if (request == null) return ControlDecision.Ignored(IgnoreReason.MALFORMED)
        if (!ControlSecret.matches(secrets.current(), request.secret)) return ControlDecision.Ignored(IgnoreReason.UNAUTHORIZED)
        val command = ControlCommand.fromWireName(request.command)
            ?: return badRequest(ControlContract.DATA_BAD_COMMAND)
        val profileId = request.profileId.orEmpty()
        if (command == ControlCommand.ACTIVATE_PROFILE && !ContractPatterns.PROFILE_ID.matches(profileId)) {
            return badRequest(ControlContract.DATA_BAD_PROFILE_ID)
        }
        return execute(command, profileId)
    }

    private suspend fun execute(command: ControlCommand, profileId: String): ControlDecision = try {
        val status = withTimeoutOrNull(TIMEOUT_MILLIS) { run(command, profileId) }
        if (status == null) {
            ControlDecision.Replied(ControlContract.RESULT_TIMEOUT, DATA_TIMEOUT)
        } else {
            ControlDecision.Replied(ControlContract.RESULT_OK, DATA_OK_PREFIX + status.state.wireName())
        }
    } catch (e: SatsumaException.Unavailable) {
        ControlDecision.Replied(ControlContract.RESULT_UNAVAILABLE, DATA_UNAVAILABLE)
    } catch (e: SatsumaException.Rpc) {
        ControlDecision.Replied(ControlContract.RESULT_DAEMON_ERROR, DATA_RPC_PREFIX + e.code)
    } catch (e: SatsumaException.Transport) {
        ControlDecision.Replied(ControlContract.RESULT_DAEMON_ERROR, DATA_TRANSPORT)
    }

    private suspend fun run(command: ControlCommand, profileId: String): DaemonStatus = when (command) {
        ControlCommand.START -> api.startProxy()
        ControlCommand.STOP -> api.stopProxy()
        ControlCommand.RESTART -> api.restartProxy()
        ControlCommand.TOGGLE -> if (api.status().state.proxyEngaged()) api.stopProxy() else api.startProxy()
        ControlCommand.ACTIVATE_PROFILE -> api.activateProfile(profileId)
    }

    private fun badRequest(data: String) = ControlDecision.Replied(ControlContract.RESULT_BAD_REQUEST, data)

    companion object {
        private const val TAG = "Control"

        /** Below the 10 s limit of a foreground broadcast; a timeout means the outcome is unknown. */
        const val TIMEOUT_MILLIS = 9_000L

        const val DATA_OK_PREFIX = "ok:"
        const val DATA_RPC_PREFIX = "rpc:"
        const val DATA_UNAVAILABLE = "unavailable"
        const val DATA_TRANSPORT = "transport"
        const val DATA_TIMEOUT = "timeout"
    }
}
