package org.getmikan.satsuma.core.data.apps

/** How an Android user relates to the one the app runs in. */
enum class UserProfileKind {
    /** The user the app runs in. */
    PERSONAL,

    /** A profile of the same person: work profile, private space, app clone. */
    PROFILE,

    /** Another user of the device. */
    OTHER_USER,
}
