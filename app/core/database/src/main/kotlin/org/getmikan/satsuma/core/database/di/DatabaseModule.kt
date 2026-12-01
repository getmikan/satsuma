package org.getmikan.satsuma.core.database.di

import androidx.room.Room
import org.getmikan.satsuma.core.database.SatsumaDatabase
import org.koin.android.ext.koin.androidContext
import org.koin.dsl.module

val databaseModule = module {
    single {
        Room.databaseBuilder(androidContext(), SatsumaDatabase::class.java, SatsumaDatabase.FILE_NAME).build()
    }
    single { get<SatsumaDatabase>().profileDao() }
    single { get<SatsumaDatabase>().selectedNodeDao() }
    single { get<SatsumaDatabase>().profileOverrideDao() }
}
