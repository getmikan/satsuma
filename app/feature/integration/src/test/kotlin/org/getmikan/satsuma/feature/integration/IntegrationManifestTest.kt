package org.getmikan.satsuma.feature.integration

import android.Manifest
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.service.quicksettings.TileService
import androidx.test.core.app.ApplicationProvider
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue
import org.getmikan.satsuma.feature.integration.control.ControlApiSwitch
import org.getmikan.satsuma.feature.integration.control.ControlContract
import org.getmikan.satsuma.feature.integration.control.ControlReceiver
import org.getmikan.satsuma.feature.integration.tile.SatsumaTileService
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

/** The manifest is part of the security boundary: these declarations must not drift. */
@RunWith(RobolectricTestRunner::class)
class IntegrationManifestTest {
    private val context: Context = ApplicationProvider.getApplicationContext()
    private val packageManager = context.packageManager
    private val receiver = ComponentName(context, ControlReceiver::class.java)

    @Test
    fun intentApiReceiverIsDisabledUntilTheUserTurnsItOn() {
        val info = packageManager.getReceiverInfo(
            receiver,
            PackageManager.ComponentInfoFlags.of(PackageManager.MATCH_DISABLED_COMPONENTS.toLong()),
        )

        assertFalse(info.enabled, "the manifest must declare the receiver disabled")
        assertTrue(info.exported, "automation apps need an exported receiver")
        assertNull(info.permission)
        assertEquals(PackageManager.COMPONENT_ENABLED_STATE_DEFAULT, packageManager.getComponentEnabledSetting(receiver))
        assertFalse(ControlApiSwitch(context).isEnabled())
    }

    @Test
    fun enabledReceiverAnswersTheControlAction() {
        ControlApiSwitch(context).setEnabled(true)

        val receivers = packageManager.queryBroadcastReceivers(
            Intent(ControlContract.ACTION).setPackage(context.packageName),
            PackageManager.ResolveInfoFlags.of(0),
        )

        assertEquals(listOf(ControlReceiver::class.java.name), receivers.map { it.activityInfo.name })
    }

    @Test
    fun tileServiceCanOnlyBeBoundBySystemUi() {
        val info = packageManager.getServiceInfo(
            ComponentName(context, SatsumaTileService::class.java),
            PackageManager.ComponentInfoFlags.of(PackageManager.GET_META_DATA.toLong()),
        )

        assertEquals(Manifest.permission.BIND_QUICK_SETTINGS_TILE, info.permission)
        assertTrue(info.metaData.getBoolean(TileService.META_DATA_TOGGLEABLE_TILE))
    }
}
