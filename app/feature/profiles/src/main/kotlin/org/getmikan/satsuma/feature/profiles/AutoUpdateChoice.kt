package org.getmikan.satsuma.feature.profiles

import androidx.annotation.StringRes

/** Automatic update intervals offered for subscriptions; [hours] 0 is off, null takes the panel's own. */
enum class AutoUpdateChoice(val hours: Int?, @param:StringRes val label: Int) {
    FROM_PANEL(null, R.string.profiles_interval_panel),
    OFF(0, R.string.profiles_interval_off),
    SIX_HOURS(6, R.string.profiles_interval_6h),
    TWELVE_HOURS(12, R.string.profiles_interval_12h),
    DAILY(24, R.string.profiles_interval_24h),
    THREE_DAYS(72, R.string.profiles_interval_72h),
    WEEKLY(168, R.string.profiles_interval_168h),
    ;

    companion object {
        /** Choices for a profile that exists: the panel's interval was already applied when it was added. */
        val FIXED = entries.filter { it.hours != null }

        fun of(hours: Int): AutoUpdateChoice? = FIXED.firstOrNull { it.hours == hours }
    }
}
