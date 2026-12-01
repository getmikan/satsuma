package org.getmikan.satsuma.core.ui.notice

import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.junit4.v2.createComposeRule
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.ui.R
import org.junit.Rule
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [36])
class NoticeEffectTest {
    @get:Rule
    val compose = createComposeRule()

    private val snackbar = SnackbarHostState()

    private fun show(first: Notice) {
        var notice by mutableStateOf<Notice?>(first)
        compose.setContent { NoticeEffect(notice, snackbar, onShown = { notice = null }) }
        compose.waitForIdle()
        assertNull(notice, "the notice is consumed")
    }

    // Consuming the notice restarts the effect; the snackbar must outlive that restart.
    @Test
    fun theSnackbarStaysAfterTheNoticeIsConsumed() {
        show(Notice.Done(R.string.action_retry))

        assertEquals("Retry", snackbar.currentSnackbarData?.visuals?.message)
    }

    @Test
    fun aFailureShowsItsReason() {
        show(Notice.Failure(AppError.Busy))

        assertEquals("satsumad is busy with another change. Try again in a moment.", snackbar.currentSnackbarData?.visuals?.message)
    }
}
