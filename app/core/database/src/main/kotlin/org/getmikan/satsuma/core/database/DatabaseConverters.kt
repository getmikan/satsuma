package org.getmikan.satsuma.core.database

import androidx.room.TypeConverter
import java.time.Instant
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json

/** Instants as epoch milliseconds, string lists as a JSON array. */
internal class DatabaseConverters {
    private val stringList = ListSerializer(String.serializer())

    @TypeConverter
    fun instantToMillis(value: Instant?): Long? = value?.toEpochMilli()

    @TypeConverter
    fun millisToInstant(value: Long?): Instant? = value?.let(Instant::ofEpochMilli)

    @TypeConverter
    fun stringsToJson(value: List<String>): String = Json.encodeToString(stringList, value)

    @TypeConverter
    fun jsonToStrings(value: String): List<String> = Json.decodeFromString(stringList, value)
}
