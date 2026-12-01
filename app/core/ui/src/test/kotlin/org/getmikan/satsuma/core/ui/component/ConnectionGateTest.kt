package org.getmikan.satsuma.core.ui.component

import androidx.compose.material3.Text
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import java.time.Instant
import kotlin.test.Test
import kotlin.test.assertEquals
import org.getmikan.satsuma.core.model.SatsumaContract
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.junit.Rule
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class ConnectionGateTest {
    @get:Rule
    val compose = createComposeRule()

    @Test
    fun theContentShowsOnlyWhileConnected() {
        compose.setContent {
            ConnectionGate(DaemonConnectionState.Connected(SatsumaContract.DEFAULT_APP_PORT, Instant.MAX), onConnect = {}) { Text("content") }
        }

        compose.onNodeWithText("content").assertIsDisplayed()
    }

    @Test
    fun missingRootIsExplainedAndRetried() {
        var connects = 0
        compose.setContent {
            ConnectionGate(DaemonConnectionState.NoRoot, onConnect = { connects++ }) { Text("content") }
        }

        compose.onNodeWithText("Root access needed").assertIsDisplayed()
        compose.onNodeWithText("Retry").performClick()
        assertEquals(1, connects)
        compose.onNodeWithText("content").assertDoesNotExist()
    }

    @Test
    fun aFailedHandshakeShowsItsDetail() {
        compose.setContent {
            ConnectionGate(DaemonConnectionState.Failed("auth-issue exited with 4"), onConnect = {}) { Text("content") }
        }

        compose.onNodeWithText("auth-issue exited with 4").assertIsDisplayed()
    }

    @Test
    fun aDroppedConnectionReconnectsByItself() {
        var connects = 0
        compose.setContent {
            ConnectionGate(DaemonConnectionState.Disconnected, onConnect = { connects++ }) { Text("content") }
        }

        compose.waitForIdle()
        assertEquals(1, connects)
    }
}
