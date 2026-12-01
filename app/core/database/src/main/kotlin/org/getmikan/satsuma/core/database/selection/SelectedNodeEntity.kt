package org.getmikan.satsuma.core.database.selection

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.ForeignKey
import org.getmikan.satsuma.core.database.profile.ProfileEntity

/** The node the user picked in a Selector group of a profile, restored after the profile is reloaded. */
@Entity(
    tableName = "selected_nodes",
    primaryKeys = ["profile_id", "group_name"],
    foreignKeys = [
        ForeignKey(
            entity = ProfileEntity::class,
            parentColumns = ["id"],
            childColumns = ["profile_id"],
            onDelete = ForeignKey.CASCADE,
        ),
    ],
)
data class SelectedNodeEntity(
    @ColumnInfo(name = "profile_id")
    val profileId: String,
    @ColumnInfo(name = "group_name")
    val groupName: String,
    @ColumnInfo(name = "node_name")
    val nodeName: String,
)
