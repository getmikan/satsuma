package org.getmikan.satsuma.core.data.profiles

import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.database.profile.ProfileEntity
import org.getmikan.satsuma.core.database.profile.ProfileSource
import org.getmikan.satsuma.core.database.profile.SubscriptionUsage
import org.getmikan.satsuma.core.database.profile.UpdateFailure
import org.getmikan.satsuma.core.model.ProfileInfo

/** Translation between the Room rows and what the screens see. */
internal object ProfileRows {
    private const val MAX_DETAIL_LENGTH = 8 * 1024

    fun item(info: ProfileInfo, row: ProfileEntity?): ProfileItem = ProfileItem(
        id = info.id,
        name = info.name,
        active = info.active,
        updatedAt = info.updatedAt,
        sizeBytes = info.sizeBytes,
        subscription = row?.takeIf { it.source == ProfileSource.SUBSCRIPTION }?.let(::details),
    )

    fun usage(quota: TrafficQuota?): SubscriptionUsage? =
        quota?.let { SubscriptionUsage(it.upload, it.download, it.total, it.expireAt) }

    /** How a failed update is stored; daemon failures other than an invalid profile keep no detail. */
    fun failure(error: AppError): Pair<UpdateFailure, String?> = when (error) {
        is AppError.DownloadHttp -> UpdateFailure.HTTP to error.status.toString()
        AppError.ProfileTooLarge -> UpdateFailure.TOO_LARGE to null
        AppError.DownloadEmpty -> UpdateFailure.EMPTY to null
        AppError.DownloadFailed -> UpdateFailure.NETWORK to null
        is AppError.ConfigInvalid -> UpdateFailure.INVALID_PROFILE to error.output.take(MAX_DETAIL_LENGTH)
        AppError.OverridesUnsupported -> UpdateFailure.OVERRIDES to null
        else -> UpdateFailure.DAEMON to null
    }

    private fun details(row: ProfileEntity) = SubscriptionDetails(
        host = row.subscriptionUrl?.let(SubscriptionUrls::hostOf).orEmpty(),
        autoUpdateHours = row.autoUpdateHours,
        lastSuccessAt = row.lastSuccessAt,
        lastError = row.lastFailure?.let { error(it, row.lastFailureDetail) },
        quota = row.usage?.let { TrafficQuota(it.upload, it.download, it.total, it.expireAt) },
    )

    private fun error(failure: UpdateFailure, detail: String?): AppError = when (failure) {
        UpdateFailure.HTTP -> AppError.DownloadHttp(detail?.toIntOrNull() ?: 0)
        UpdateFailure.TOO_LARGE -> AppError.ProfileTooLarge
        UpdateFailure.EMPTY -> AppError.DownloadEmpty
        UpdateFailure.NETWORK -> AppError.DownloadFailed
        UpdateFailure.INVALID_PROFILE -> AppError.ConfigInvalid(detail.orEmpty())
        UpdateFailure.OVERRIDES -> AppError.OverridesUnsupported
        UpdateFailure.DAEMON -> AppError.DaemonUnreachable
    }
}
