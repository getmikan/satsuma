package org.getmikan.satsuma.core.data.apps

import android.content.Context
import android.os.Process
import android.os.UserHandle
import android.os.UserManager
import org.getmikan.satsuma.core.model.SatsumaContract

/** Tells the app's own user from its profiles (work profile and the like) and from other users. */
class UserProfiles(context: Context) {
    private val userManager = context.getSystemService(UserManager::class.java)

    /** userId = uid / 100000 on every Android version this app supports. */
    val ownUserId: Int = Process.myUid() / SatsumaContract.PER_USER_RANGE

    fun kindOf(userId: Int): UserProfileKind = when {
        userId == ownUserId -> UserProfileKind.PERSONAL
        handleOf(userId) in userManager.userProfiles -> UserProfileKind.PROFILE
        else -> UserProfileKind.OTHER_USER
    }

    fun handleOf(userId: Int): UserHandle = UserHandle.getUserHandleForUid(userId * SatsumaContract.PER_USER_RANGE)
}
