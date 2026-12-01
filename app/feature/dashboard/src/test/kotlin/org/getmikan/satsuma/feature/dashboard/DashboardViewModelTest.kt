package org.getmikan.satsuma.feature.dashboard

import app.cash.turbine.ReceiveTurbine
import app.cash.turbine.test
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.CitrusHttpClients
import org.getmikan.satsuma.core.common.dispatch.AppDispatchers
import org.getmikan.satsuma.core.common.error.AppError
import org.getmikan.satsuma.core.data.daemon.DaemonRepository
import org.getmikan.satsuma.core.data.telemetry.TelemetryRepository
import org.getmikan.satsuma.core.model.DaemonState
import org.getmikan.satsuma.core.model.DaemonStatus
import org.getmikan.satsuma.core.model.api.SatsumaException
import org.getmikan.satsuma.core.model.rpc.RpcErrorCodes
import org.getmikan.satsuma.core.model.rpc.RpcErrorData
import org.getmikan.satsuma.core.testing.FakeDaemonApi
import org.getmikan.satsuma.core.testing.SilentLogger
import org.getmikan.satsuma.core.ui.notice.Notice

@OptIn(ExperimentalCoroutinesApi::class)
class DashboardViewModelTest {
    private val api = FakeDaemonApi()
    @BeforeTest
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        api.status = DaemonStatus(state = DaemonState.STOPPED)
    }

    @AfterTest
    fun tearDown() {
        Dispatchers.resetMain()
    }

    // The core stays stopped in these tests, so the Citrus client never opens a socket.
    private fun TestScope.viewModel(): DashboardViewModel {
        val daemon = DaemonRepository(api, backgroundScope, SilentLogger)
        val citrus = CitrusApiClient(api, CitrusHttpClients.rest(), CitrusHttpClients.sockets(), AppDispatchers(Dispatchers.IO, Dispatchers.Default), SilentLogger)
        return DashboardViewModel(daemon, TelemetryRepository(citrus, api, daemon))
    }

    private suspend fun ReceiveTurbine<DashboardUiState>.awaitUntil(predicate: (DashboardUiState) -> Boolean): DashboardUiState {
        while (true) {
            val state = awaitItem()
            if (predicate(state)) return state
        }
    }

    @Test
    fun theStatusArrivesAndThePowerButtonStartsTheProxy() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            assertFalse(awaitUntil { it.status != null }.proxyOn)
            viewModel.toggleProxy()
            assertTrue(awaitUntil { it.status?.state == DaemonState.RUNNING && it.pending == null }.proxyOn)
            cancelAndIgnoreRemainingEvents()
        }
        assertEquals(1, api.calls.count { it == "start" })
    }

    @Test
    fun aRefusedStartExplainsWhy() = runTest {
        api.failures["start"] = SatsumaException.Rpc(RpcErrorCodes.INVALID_STATE, "invalid_state", RpcErrorData(reason = "no active profile"))
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.status != null }
            viewModel.toggleProxy()
            val failed = awaitUntil { it.notice != null }
            assertEquals(Notice.Failure(AppError.InvalidState("no active profile")), failed.notice)
            assertNull(failed.pending)
            viewModel.onNoticeShown()
            assertNull(awaitUntil { it.notice == null }.notice)
            cancelAndIgnoreRemainingEvents()
        }
    }

    @Test
    fun quickActionsReportWhatTheyDid() = runTest {
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.status != null }
            viewModel.flushDns()
            assertEquals(Notice.Done(R.string.dashboard_dns_flushed), awaitUntil { it.notice != null }.notice)
            cancelAndIgnoreRemainingEvents()
        }
        assertTrue("flushDns" in api.calls)
    }

    @Test
    fun onlyOneActionRunsAtATime() = runTest {
        val gate = CompletableDeferred<Unit>()
        api.gate = gate
        val viewModel = viewModel()

        viewModel.state.test(timeout = FLOW_TIMEOUT) {
            awaitUntil { it.status != null }
            viewModel.toggleProxy()
            awaitUntil { it.pending == DashboardAction.START }
            viewModel.restart()
            viewModel.closeConnections()
            gate.complete(Unit)
            awaitUntil { it.pending == null }
            cancelAndIgnoreRemainingEvents()
        }
        assertFalse("restart" in api.calls || "closeAllConnections" in api.calls)
    }
}

/**
 * Flows here cross real threads (Room, OkHttp, Robolectric); the first query of a cold test JVM
 * can take several seconds under a parallel build, well past Turbine's 3 s default.
 */
private val FLOW_TIMEOUT = 15.seconds
