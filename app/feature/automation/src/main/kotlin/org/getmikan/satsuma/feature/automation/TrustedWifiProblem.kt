package org.getmikan.satsuma.feature.automation

import androidx.annotation.StringRes

/** Why a network cannot be trusted; [message] tells the user. */
enum class TrustedWifiProblem(@param:StringRes val message: Int) {
    INVALID_SSID(R.string.automation_invalid_ssid),
    INVALID_BSSID(R.string.automation_invalid_bssid),
    LABEL_TOO_LONG(R.string.automation_label_too_long),
    DUPLICATE_NETWORK(R.string.automation_duplicate_network),
    LIMIT_REACHED(R.string.automation_limit_reached),
}
