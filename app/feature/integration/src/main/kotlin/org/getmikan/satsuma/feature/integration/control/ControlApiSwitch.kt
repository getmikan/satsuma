package org.getmikan.satsuma.feature.integration.control

import android.content.ComponentName
import android.content.Context
import android.content.pm.PackageManager

/**
 * The on/off switch of the Intent API is the enabled state of [ControlReceiver] itself: while it is
 * off the system delivers nothing to the app, and the setting survives reboots in PackageManager.
 */
class ControlApiSwitch(private val context: Context) {
    private val component = ComponentName(context, ControlReceiver::class.java)

    /**
     * Only an explicit ENABLED counts. The manifest declares the receiver disabled; if a manifest
     * merge ever flipped that default, DEFAULT would still read as off here.
     */
    fun isEnabled(): Boolean =
        context.packageManager.getComponentEnabledSetting(component) == PackageManager.COMPONENT_ENABLED_STATE_ENABLED

    fun setEnabled(enabled: Boolean) {
        val state = if (enabled) {
            PackageManager.COMPONENT_ENABLED_STATE_ENABLED
        } else {
            PackageManager.COMPONENT_ENABLED_STATE_DISABLED
        }
        // Without DONT_KILL_APP the system kills the app that just flipped its own component.
        context.packageManager.setComponentEnabledSetting(component, state, PackageManager.DONT_KILL_APP)
    }
}
