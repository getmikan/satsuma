package org.getmikan.satsuma.feature.integration.control

import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64

/** The shared secret of the Intent API: 256 random bits, base64url without padding (43 characters). */
object ControlSecret {
    const val BYTES = 32

    /** base64url keeps the secret free of characters that need quoting in adb, Tasker or MacroDroid. */
    fun generate(random: SecureRandom): String {
        val bytes = ByteArray(BYTES)
        random.nextBytes(bytes)
        return Base64.getUrlEncoder().withoutPadding().encodeToString(bytes)
    }

    /** Constant-time comparison, so response timing does not reveal how much of a guess was right. */
    fun matches(expected: String?, candidate: String?): Boolean {
        if (expected.isNullOrEmpty() || candidate.isNullOrEmpty()) return false
        return MessageDigest.isEqual(expected.toByteArray(Charsets.UTF_8), candidate.toByteArray(Charsets.UTF_8))
    }
}
