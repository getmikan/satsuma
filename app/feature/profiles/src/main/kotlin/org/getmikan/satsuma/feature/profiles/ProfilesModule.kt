package org.getmikan.satsuma.feature.profiles

import org.getmikan.satsuma.feature.profiles.editor.ProfileEditorViewModel
import org.koin.android.ext.koin.androidContext
import org.koin.core.module.dsl.viewModel
import org.koin.core.module.dsl.viewModelOf
import org.koin.dsl.module

val profilesModule = module {
    single { ProfileFileReader(androidContext().contentResolver, get()) }
    viewModelOf(::ProfilesViewModel)
    viewModel { params -> ProfileEditorViewModel(initialProfileId = params.get(), repository = get()) }
}
