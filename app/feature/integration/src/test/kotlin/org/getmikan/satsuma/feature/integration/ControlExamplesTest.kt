package org.getmikan.satsuma.feature.integration

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue
import org.getmikan.satsuma.feature.integration.control.ControlCommand

class ControlExamplesTest {
    private val packageName = "org.getmikan.satsuma"

    @Test
    fun adbExampleNamesThePackageSoTheManifestReceiverGetsIt() {
        assertEquals(
            "adb shell am broadcast -a org.getmikan.satsuma.action.CONTROL -p org.getmikan.satsuma " +
                "--es command start --es secret S3cr3t",
            ControlExamples.adb(packageName, "S3cr3t", ControlCommand.START),
        )
    }

    @Test
    fun activateProfileExampleCarriesTheProfileId() {
        assertEquals(
            "adb shell am broadcast -a org.getmikan.satsuma.action.CONTROL -p org.getmikan.satsuma " +
                "--es command activate_profile --es profile_id home --es secret S3cr3t",
            ControlExamples.adb(packageName, "S3cr3t", ControlCommand.ACTIVATE_PROFILE, ControlExamples.SAMPLE_PROFILE_ID),
        )
    }

    @Test
    fun automationAppExamplesSetPackageAndSecret() {
        listOf(ControlExamples.taskerFields(packageName, "S3cr3t"), ControlExamples.macroDroidFields(packageName, "S3cr3t"))
            .forEach { fields ->
                val values = fields.map { it.value }
                assertTrue(packageName in values)
                assertTrue(values.any { it.startsWith("secret") && it.endsWith("S3cr3t") })
                assertTrue(values.any { it.startsWith("command") && it.endsWith("start") })
            }
    }
}
