package org.getmikan.satsuma.core.database.overrides

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import kotlinx.coroutines.flow.Flow

@Dao
interface ProfileOverrideDao {
    @Query("SELECT * FROM profile_overrides WHERE profile_id = :profileId")
    fun observe(profileId: String): Flow<ProfileOverrideEntity?>

    @Query("SELECT * FROM profile_overrides WHERE profile_id = :profileId")
    suspend fun get(profileId: String): ProfileOverrideEntity?

    @Upsert
    suspend fun upsert(overrides: ProfileOverrideEntity)
}
