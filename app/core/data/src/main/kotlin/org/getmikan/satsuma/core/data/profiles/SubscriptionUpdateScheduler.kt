package org.getmikan.satsuma.core.data.profiles

import androidx.work.Constraints
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import java.time.Duration

/** One hourly check; each subscription decides by its own interval whether it is due. */
class SubscriptionUpdateScheduler(private val workManager: WorkManager) {
    fun schedule() {
        val request = PeriodicWorkRequestBuilder<SubscriptionUpdateWorker>(CHECK_INTERVAL)
            .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
            .build()
        workManager.enqueueUniquePeriodicWork(WORK_NAME, ExistingPeriodicWorkPolicy.KEEP, request)
    }

    private companion object {
        const val WORK_NAME = "subscription-updates"
        val CHECK_INTERVAL: Duration = Duration.ofHours(1)
    }
}
