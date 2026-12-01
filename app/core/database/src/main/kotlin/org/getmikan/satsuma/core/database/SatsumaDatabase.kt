package org.getmikan.satsuma.core.database

import androidx.room.Database
import androidx.room.RoomDatabase
import androidx.room.TypeConverters
import org.getmikan.satsuma.core.database.overrides.ProfileOverrideDao
import org.getmikan.satsuma.core.database.overrides.ProfileOverrideEntity
import org.getmikan.satsuma.core.database.profile.ProfileDao
import org.getmikan.satsuma.core.database.profile.ProfileEntity
import org.getmikan.satsuma.core.database.selection.SelectedNodeDao
import org.getmikan.satsuma.core.database.selection.SelectedNodeEntity

/** App-side data around daemon profiles. Schemas are exported to core/database/schemas for migration tests. */
@Database(
    entities = [ProfileEntity::class, SelectedNodeEntity::class, ProfileOverrideEntity::class],
    version = SatsumaDatabase.VERSION,
    exportSchema = true,
)
@TypeConverters(DatabaseConverters::class)
abstract class SatsumaDatabase : RoomDatabase() {
    abstract fun profileDao(): ProfileDao

    abstract fun selectedNodeDao(): SelectedNodeDao

    abstract fun profileOverrideDao(): ProfileOverrideDao

    companion object {
        const val VERSION = 1
        const val FILE_NAME = "satsuma.db"
    }
}
