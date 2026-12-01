package org.getmikan.satsuma.feature.profiles

/** A profile picked with the system file picker; not a data class, the content stays out of logs. */
class ProfileFile(val displayName: String, val content: String)
