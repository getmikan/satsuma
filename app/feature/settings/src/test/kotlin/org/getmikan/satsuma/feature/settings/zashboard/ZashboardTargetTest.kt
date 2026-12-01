package org.getmikan.satsuma.feature.settings.zashboard

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue
import org.getmikan.satsuma.core.model.CitrusCredentials
import org.getmikan.satsuma.core.model.SatsumaContract

class ZashboardTargetTest {
    private val credentials = CitrusCredentials(controllerUrl = CONTROLLER, secret = "s3cr\"et'</script>", uiUrl = "$CONTROLLER/ui/")

    @Test
    fun onlyTheDashboardOriginIsAllowed() {
        val target = assertNotNull(ZashboardTarget.from(credentials))

        assertEquals(CONTROLLER, target.origin)
        assertTrue(target.isOwnOrigin("$CONTROLLER/ui/#/proxies"))
        assertFalse(target.isOwnOrigin("https://${SatsumaContract.CITRUS_CONTROLLER_ADDR}/ui/"))
        assertFalse(target.isOwnOrigin("http://127.0.0.1:${target.port + 1}/"))
        assertFalse(target.isOwnOrigin("http://evil.example/ui/"))
        assertFalse(target.isOwnOrigin("not a url"))
    }

    @Test
    fun aDashboardOffLoopbackOrElsewhereThanTheControllerIsRefused() {
        assertNull(ZashboardTarget.from(credentials.copy(uiUrl = "http://192.168.1.2:$CONTROLLER_PORT/ui/")))
        assertNull(ZashboardTarget.from(credentials.copy(uiUrl = "http://127.0.0.1:80/ui/")))
        assertNull(ZashboardTarget.from(credentials.copy(secret = "")))
    }

    // SAT-003: any app can take a port from 1024 up while Citrus restarts and serve its own page there.
    @Test
    fun aDashboardOnAPortAnyAppCanBindIsRefused() {
        val unprivileged = "http://127.0.0.1:${SatsumaContract.PRIVILEGED_PORT_LIMIT}"

        assertNull(ZashboardTarget.from(credentials.copy(controllerUrl = unprivileged, uiUrl = "$unprivileged/ui/")))
    }

    @Test
    fun theSecretStaysOutOfToStringAndIsEscapedInScripts() {
        val target = assertNotNull(ZashboardTarget.from(credentials))

        assertFalse("s3cr" in target.toString())
        val script = ZashboardScripts.connect(target)
        assertTrue("\"s3cr\\\"et'</script>\"" in script, "the secret is a JSON string literal")
        assertFalse("s3cr" in ZashboardScripts.forget(target))
        assertEquals(1, Regex("\"127.0.0.1\"").findAll(script).count())
    }

    private companion object {
        const val CONTROLLER = "http://${SatsumaContract.CITRUS_CONTROLLER_ADDR}"
        val CONTROLLER_PORT = SatsumaContract.CITRUS_CONTROLLER_ADDR.substringAfterLast(':')
    }
}
