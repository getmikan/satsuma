package org.getmikan.satsuma.feature.profiles.editor

import kotlinx.serialization.Serializable

/** The YAML editor of one profile; an empty [profileId] starts a new local profile. */
@Serializable
data class ProfileEditorRoute(val profileId: String = "")
