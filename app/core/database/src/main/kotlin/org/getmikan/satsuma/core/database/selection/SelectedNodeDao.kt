package org.getmikan.satsuma.core.database.selection

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert

@Dao
interface SelectedNodeDao {
    @Query("SELECT * FROM selected_nodes WHERE profile_id = :profileId")
    suspend fun forProfile(profileId: String): List<SelectedNodeEntity>

    @Upsert
    suspend fun upsert(selection: SelectedNodeEntity)
}
