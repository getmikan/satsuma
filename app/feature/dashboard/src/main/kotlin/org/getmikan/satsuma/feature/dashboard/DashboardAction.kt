package org.getmikan.satsuma.feature.dashboard

/** The action in flight; the dashboard runs one at a time. */
enum class DashboardAction {
    START,
    STOP,
    RESTART,
    FLUSH_DNS,
    CLOSE_CONNECTIONS,
}
