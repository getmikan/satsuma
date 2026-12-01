package org.getmikan.satsuma.feature.automation

import org.getmikan.satsuma.core.model.TrustedWifi

/** Result of [TrustedWifiValidator.validate]. */
sealed interface TrustedWifiCheck {
    data class Valid(val wifi: TrustedWifi) : TrustedWifiCheck

    data class Invalid(val problem: TrustedWifiProblem) : TrustedWifiCheck
}
