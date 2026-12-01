package org.getmikan.satsuma.core.database.overrides

import androidx.room.ColumnInfo
import androidx.room.Entity
import androidx.room.ForeignKey
import androidx.room.PrimaryKey
import org.getmikan.satsuma.core.database.profile.ProfileEntity

/**
 * The user's additions to a profile that survive subscription updates: rules put in front of the
 * profile rules, in order (for example DOMAIN-SUFFIX,example.org,DIRECT).
 */
@Entity(
    tableName = "profile_overrides",
    foreignKeys = [
        ForeignKey(
            entity = ProfileEntity::class,
            parentColumns = ["id"],
            childColumns = ["profile_id"],
            onDelete = ForeignKey.CASCADE,
        ),
    ],
)
data class ProfileOverrideEntity(
    @PrimaryKey
    @ColumnInfo(name = "profile_id")
    val profileId: String,
    @ColumnInfo(name = "prepend_rules")
    val prependRules: List<String>,
)
