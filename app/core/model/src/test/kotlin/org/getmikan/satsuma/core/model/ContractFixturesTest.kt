package org.getmikan.satsuma.core.model

import java.io.File
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue
import kotlin.test.fail
import kotlinx.serialization.KSerializer
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.getmikan.satsuma.core.model.event.CitrusEvent
import org.getmikan.satsuma.core.model.event.DaemonEvent
import org.getmikan.satsuma.core.model.event.DaemonEventEnvelope
import org.getmikan.satsuma.core.model.event.DaemonEventTypes
import org.getmikan.satsuma.core.model.rpc.AgeKeyParams
import org.getmikan.satsuma.core.model.rpc.AuthIssueParams
import org.getmikan.satsuma.core.model.rpc.CoreUpdateParams
import org.getmikan.satsuma.core.model.rpc.IdParams
import org.getmikan.satsuma.core.model.rpc.LogsTailParams
import org.getmikan.satsuma.core.model.rpc.ProfilePutParams
import org.getmikan.satsuma.core.model.rpc.RpcMethods
import org.getmikan.satsuma.core.model.rpc.RpcRequest
import org.getmikan.satsuma.core.model.rpc.RpcResponse
import org.getmikan.satsuma.core.model.rpc.SatsumaJson
import org.getmikan.satsuma.core.model.rpc.SettingsUpdateParams
import org.getmikan.satsuma.core.model.rpc.ValidateParams

/** The Kotlin side of the contract must round-trip the same golden fixtures as the Go daemon. */
class ContractFixturesTest {
    private val protoDir = File(System.getProperty("satsuma.proto.dir") ?: "../../../proto/satsuma/v1")
    private val json = SatsumaJson.strict

    private val registry: Map<String, KSerializer<*>> = mapOf(
        "Settings" to Settings.serializer(),
        "SettingsUpdateParams" to SettingsUpdateParams.serializer(),
        "DaemonStatus" to DaemonStatus.serializer(),
        "GuardStatus" to GuardStatus.serializer(),
        "NetworkSnapshot" to NetworkSnapshot.serializer(),
        "NetworkReport" to NetworkReport.serializer(),
        "ProfileList" to ProfileList.serializer(),
        "ProfileContent" to ProfileContent.serializer(),
        "ProfilePutParams" to ProfilePutParams.serializer(),
        "IdParams" to IdParams.serializer(),
        "ValidateParams" to ValidateParams.serializer(),
        "ValidationResult" to ValidationResult.serializer(),
        "PackageList" to PackageList.serializer(),
        "LogsTailParams" to LogsTailParams.serializer(),
        "LogsTailResult" to LogsTailResult.serializer(),
        "CitrusCredentials" to CitrusCredentials.serializer(),
        "CoreUpdateParams" to CoreUpdateParams.serializer(),
        "CoreUpdateResult" to CoreUpdateResult.serializer(),
        "CoreUpdateProgress" to CoreUpdateProgress.serializer(),
        "AgeKeyParams" to AgeKeyParams.serializer(),
        "AgeKeyResult" to AgeKeyResult.serializer(),
        "AuthIssueParams" to AuthIssueParams.serializer(),
        "AuthGrant" to AuthGrant.serializer(),
        "Ok" to Ok.serializer(),
        "Dropped" to Dropped.serializer(),
        "CitrusEvent" to CitrusEvent.serializer(),
        "DaemonEvent" to DaemonEventEnvelope.serializer(),
        "RpcRequest" to RpcRequest.serializer(),
        "RpcResponse" to RpcResponse.serializer(),
    )

    @Test
    fun everyFixtureRoundTrips() {
        val index = json.parseToJsonElement(File(protoDir, "fixtures/index.json").readText()).jsonObject
        assertTrue(index.isNotEmpty(), "fixtures/index.json is empty")
        for ((file, typeName) in index) {
            val serializer = registry[typeName.jsonPrimitive.content] ?: fail("no Kotlin type for $typeName ($file)")
            val original = json.parseToJsonElement(File(protoDir, "fixtures/$file").readText())
            val value = roundTrip(file, serializer, original)
            if (value is DaemonEventEnvelope) {
                val event = DaemonEvent.decode(json, value)
                assertTrue(event !is DaemonEvent.Unknown, "$file: event type ${value.type} is not decoded")
            }
        }
    }

    @Test
    fun methodsAndEventsMatchTheSchema() {
        val schema = json.parseToJsonElement(File(protoDir, "ipc_schema.json").readText()).jsonObject
        assertEquals(schema.getValue("x-methods").jsonObject.keys.sorted(), RpcMethods.all.sorted())
        assertEquals(schema.getValue("x-events").jsonObject.keys.sorted(), DaemonEventTypes.all.sorted())
    }

    @Test
    fun unknownEnumValuesFallBackToDefaultsInTheLenientDecoder() {
        val status = SatsumaJson.default.decodeFromString(
            DaemonStatus.serializer(),
            """{"state":"hibernating","mode":"quantum","future_field":1}""",
        )
        assertEquals(DaemonState.STOPPED, status.state)
        assertEquals(ProxyMode.TPROXY, status.mode)
    }

    @Suppress("UNCHECKED_CAST")
    private fun roundTrip(file: String, serializer: KSerializer<*>, original: JsonElement): Any? {
        val typed = serializer as KSerializer<Any?>
        val value = json.decodeFromJsonElement(typed, original)
        val encoded = json.encodeToJsonElement(typed, value)
        assertEquals(original, encoded, "$file does not round-trip through ${serializer.descriptor.serialName}")
        return value
    }
}
