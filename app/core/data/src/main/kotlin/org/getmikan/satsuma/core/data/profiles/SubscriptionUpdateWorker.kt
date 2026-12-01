package org.getmikan.satsuma.core.data.profiles

import android.content.Context
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.error.attempt

/** The periodic sweep; per-profile outcomes are recorded by the repository, so the work itself always succeeds. */
class SubscriptionUpdateWorker(
    context: Context,
    params: WorkerParameters,
    private val profiles: ProfileRepository,
    private val logger: Logger,
) : CoroutineWorker(context, params) {

    override suspend fun doWork(): Result {
        attempt(onFailure = { error -> logger.warn(TAG, "subscription sweep stopped: ${error.javaClass.simpleName}") }) {
            profiles.updateDueSubscriptions()
        }
        return Result.success()
    }

    private companion object {
        const val TAG = "SubscriptionUpdates"
    }
}
