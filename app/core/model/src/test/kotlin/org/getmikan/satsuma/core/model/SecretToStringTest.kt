package org.getmikan.satsuma.core.model

import kotlin.test.Test
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.model.rpc.AgeKeyParams
import org.getmikan.satsuma.core.model.rpc.ProfilePutParams
import org.getmikan.satsuma.core.model.rpc.ValidateParams

/** A string template in a log line or a crash report must never carry a secret (SAT-017). */
class SecretToStringTest {
    private val secret = "fake-value-that-must-never-be-printed"

    @Test
    fun secretsNeverReachToString() {
        val printed = listOf(
            AuthGrant(port = SatsumaContract.DEFAULT_APP_PORT, token = secret),
            CitrusCredentials(controllerUrl = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}", secret = secret),
            ProfileContent(content = secret),
            AgeKeyParams(key = secret),
            ProfilePutParams(id = "home", name = "Home", content = secret),
            ValidateParams(content = secret),
        ).map { it.toString() }

        printed.forEach { assertFalse(secret in it, it) }
    }

    @Test
    fun theRestStaysReadable() {
        val printed = ProfilePutParams(id = "home", name = "Home", content = secret).toString()

        assertTrue("id=home" in printed && "name=Home" in printed, printed)
    }
}
