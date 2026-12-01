package org.getmikan.satsuma.feature.integration.control

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.ApplicationScope
import org.koin.core.component.KoinComponent
import org.koin.core.component.inject

/**
 * Entry point of the Intent API (Tasker, MacroDroid, adb). Declared exported but disabled in the
 * manifest; [ControlApiSwitch] enables it only after the user turns the API on.
 */
class ControlReceiver : BroadcastReceiver(), KoinComponent {
    private val handler: ControlRequestHandler by inject()
    private val logger: Logger by inject()

    // The command has to finish after onReceive returns, so it runs in the process-wide scope.
    private val appScope: CoroutineScope by inject(ApplicationScope)

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ControlContract.ACTION) return
        val request = ControlRequest.from(intent, logger)
        // Results only make sense for ordered broadcasts; setting them on others just logs an error.
        val ordered = isOrderedBroadcast
        val pending = goAsync()
        appScope.launch {
            try {
                val decision = handler.handle(request)
                if (ordered && decision is ControlDecision.Replied) {
                    pending.resultCode = decision.code
                    pending.resultData = decision.data
                }
            } finally {
                pending.finish()
            }
        }
    }
}
