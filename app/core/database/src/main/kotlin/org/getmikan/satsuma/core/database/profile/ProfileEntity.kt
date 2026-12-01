package org.getmikan.satsuma.core.database.profile

import androidx.room.ColumnInfo
import androidx.room.Embedded
import androidx.room.Entity
import androidx.room.PrimaryKey
import java.time.Instant

/**
 * What the app knows about a daemon profile beyond its content: where it comes from and how its
 * subscription updates went. [id] is the profile id in satsumad, which owns the content.
 */
@Entity(tableName = "profiles")
data class ProfileEntity(
    @PrimaryKey
    @ColumnInfo(name = "id")
    val id: String,
    @ColumnInfo(name = "name")
    val name: String,
    @ColumnInfo(name = "source")
    val source: ProfileSource,
    /** Holds the panel token: never logged, shown only as its host. */
    @ColumnInfo(name = "subscription_url")
    val subscriptionUrl: String? = null,
    /** 0 turns automatic updates off. */
    @ColumnInfo(name = "auto_update_hours")
    val autoUpdateHours: Int = 0,
    @ColumnInfo(name = "last_attempt_at")
    val lastAttemptAt: Instant? = null,
    @ColumnInfo(name = "last_success_at")
    val lastSuccessAt: Instant? = null,
    @ColumnInfo(name = "last_failure")
    val lastFailure: UpdateFailure? = null,
    @ColumnInfo(name = "last_failure_detail")
    val lastFailureDetail: String? = null,
    @Embedded(prefix = "usage_")
    val usage: SubscriptionUsage? = null,
)
