package org.getmikan.satsuma.feature.integration

import org.getmikan.satsuma.feature.integration.control.ControlCommand
import org.getmikan.satsuma.feature.integration.control.ControlContract

/**
 * Ready-to-use examples built from [ControlContract], so the instructions on screen cannot drift
 * from what the receiver accepts. Manifest receivers get no implicit broadcasts, so every example
 * names the package.
 */
internal object ControlExamples {
    /** An example profile id for activate_profile; any id from the profile list works. */
    const val SAMPLE_PROFILE_ID = "home"

    fun adb(packageName: String, secret: String, command: ControlCommand, profileId: String? = null): String =
        buildString {
            append("adb shell am broadcast -a ").append(ControlContract.ACTION)
            append(" -p ").append(packageName)
            append(" --es ").append(ControlContract.EXTRA_COMMAND).append(' ').append(command.wireName)
            if (profileId != null) append(" --es ").append(ControlContract.EXTRA_PROFILE_ID).append(' ').append(profileId)
            append(" --es ").append(ControlContract.EXTRA_SECRET).append(' ').append(secret)
        }

    /** Fields of Tasker's Send Intent action, in the order Tasker shows them; extras are key:value. */
    fun taskerFields(packageName: String, secret: String): List<ExampleField> = listOf(
        ExampleField(R.string.integration_field_action, ControlContract.ACTION),
        ExampleField(R.string.integration_field_extra, "${ControlContract.EXTRA_COMMAND}:${ControlCommand.START.wireName}"),
        ExampleField(R.string.integration_field_extra, "${ControlContract.EXTRA_SECRET}:$secret"),
        ExampleField(R.string.integration_field_package, packageName),
        ExampleField(R.string.integration_field_target, valueRes = R.string.integration_target_tasker),
    )

    /** Fields of MacroDroid's Send Intent action; extras are key and value pairs. */
    fun macroDroidFields(packageName: String, secret: String): List<ExampleField> = listOf(
        ExampleField(R.string.integration_field_target, valueRes = R.string.integration_target_macrodroid),
        ExampleField(R.string.integration_field_action, ControlContract.ACTION),
        ExampleField(R.string.integration_field_package, packageName),
        ExampleField(R.string.integration_field_extra, "${ControlContract.EXTRA_COMMAND} = ${ControlCommand.START.wireName}"),
        ExampleField(R.string.integration_field_extra, "${ControlContract.EXTRA_SECRET} = $secret"),
    )
}
