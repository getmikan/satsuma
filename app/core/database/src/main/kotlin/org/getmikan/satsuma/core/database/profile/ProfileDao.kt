package org.getmikan.satsuma.core.database.profile

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.Upsert
import java.time.Instant
import kotlinx.coroutines.flow.Flow

@Dao
interface ProfileDao {
    @Query("SELECT * FROM profiles ORDER BY name COLLATE NOCASE")
    fun observeAll(): Flow<List<ProfileEntity>>

    @Query("SELECT * FROM profiles WHERE id = :id")
    suspend fun get(id: String): ProfileEntity?

    @Upsert
    suspend fun upsert(profile: ProfileEntity)

    /** Rows for profiles that exist in the daemon but not here yet (created elsewhere): kept as they are when present. */
    @Insert(onConflict = OnConflictStrategy.IGNORE)
    suspend fun insertMissing(profiles: List<ProfileEntity>)

    @Query("UPDATE profiles SET name = :name WHERE id = :id")
    suspend fun rename(id: String, name: String)

    @Query("UPDATE profiles SET auto_update_hours = :hours WHERE id = :id")
    suspend fun setAutoUpdateHours(id: String, hours: Int)

    @Query(
        """
        UPDATE profiles SET last_attempt_at = :at, last_success_at = :at, last_failure = NULL, last_failure_detail = NULL,
            usage_upload = :upload, usage_download = :download, usage_total = :total, usage_expire_at = :expireAt
        WHERE id = :id
        """,
    )
    suspend fun recordSuccess(id: String, at: Instant, upload: Long?, download: Long?, total: Long?, expireAt: Instant?)

    @Query("UPDATE profiles SET last_attempt_at = :at, last_failure = :failure, last_failure_detail = :detail WHERE id = :id")
    suspend fun recordFailure(id: String, at: Instant, failure: UpdateFailure, detail: String?)

    /** Subscriptions whose interval has passed since the last attempt, failed or not. */
    @Query(
        """
        SELECT * FROM profiles
        WHERE source = 'SUBSCRIPTION' AND auto_update_hours > 0
            AND (last_attempt_at IS NULL OR last_attempt_at + auto_update_hours * 3600000 <= :now)
        """,
    )
    suspend fun dueForUpdate(now: Instant): List<ProfileEntity>

    @Query("DELETE FROM profiles WHERE id = :id")
    suspend fun delete(id: String)
}
