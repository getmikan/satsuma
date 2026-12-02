package org.getmikan.satsuma.core.data.proxies

import org.getmikan.satsuma.core.citrus.CitrusApiClient
import org.getmikan.satsuma.core.citrus.model.CitrusMode
import org.getmikan.satsuma.core.citrus.model.GroupKind
import org.getmikan.satsuma.core.model.ContractPatterns
import org.snakeyaml.engine.v2.api.Load
import org.snakeyaml.engine.v2.api.LoadSettings
import org.snakeyaml.engine.v2.exceptions.YamlEngineException

/**
 * The groups of a profile as its YAML lists them, for the proxies screen while the core is
 * stopped. Members come from `proxies` and `include-all`/`include-all-proxies` with their
 * `filter` and `exclude-filter`; nodes of providers (`use`) are known only to a running core.
 * A selector shows the remembered choice, or its first member as the core starts with.
 */
object ProfileGroups {
    private val BUILT_IN = mapOf("DIRECT" to "Direct", "REJECT" to "Reject", "REJECT-DROP" to "RejectDrop", "PASS" to "Pass", "COMPATIBLE" to "Compatible")
    private val KINDS = mapOf(
        "select" to GroupKind.SELECTOR,
        "url-test" to GroupKind.URL_TEST,
        "fallback" to GroupKind.FALLBACK,
        "load-balance" to GroupKind.LOAD_BALANCE,
        "chain" to GroupKind.CHAIN,
    )
    private const val MERGE_KEY = "<<"

    /** The groups of [content]; [chosen] maps a group to its remembered node. Null when the YAML cannot be read. */
    fun read(content: String, chosen: Map<String, String> = emptyMap()): ProxyOverview? {
        val root = load(content) ?: return null
        val proxies = root.list("proxies").mapNotNull { item ->
            val proxy = item.asMap() ?: return@mapNotNull null
            val name = proxy.string("name") ?: return@mapNotNull null
            name to proxy.string("type").orEmpty()
        }
        val proxyTypes = proxies.toMap()
        val groups = root.list("proxy-groups").mapNotNull { it.asMap() }
        val groupNames = groups.mapNotNull { it.string("name") }.toSet()
        val mode = CitrusMode.entries.firstOrNull { it.name.equals(root.string("mode"), ignoreCase = true) } ?: CitrusMode.RULE
        val visible = groups.mapNotNull { group ->
            if (group["hidden"] == true) return@mapNotNull null
            val name = group.string("name") ?: return@mapNotNull null
            val kind = KINDS[group.string("type")] ?: return@mapNotNull null
            val members = members(group, proxies.map { it.first }).distinct().map { member ->
                ProxyMember(member, typeOf(member, proxyTypes, groupNames), delay = null, isGroup = member in groupNames)
            }
            val names = members.map { it.name }
            ProxyGroup(
                name = name,
                kind = kind,
                now = if (kind == GroupKind.SELECTOR) chosen[name]?.takeIf { it in names } ?: names.firstOrNull() else null,
                members = members,
                testUrl = group.string("url")?.takeIf(String::isNotBlank) ?: CitrusApiClient.DEFAULT_TEST_URL,
                chain = null,
            )
        }
        return ProxyOverview(mode, visible)
    }

    private fun members(group: Map<String, Any?>, allProxies: List<String>): List<String> {
        val listed = group.list("proxies").mapNotNull { it as? String }
        val includeAll = group["include-all"] == true || group["include-all-proxies"] == true
        if (!includeAll) return listed
        val filters = group.string("filter")?.takeIf(String::isNotEmpty)?.split('`')?.mapNotNull(::regex)
        val excluded = group.string("exclude-filter")?.takeIf(String::isNotEmpty)?.split('`')?.mapNotNull(::regex).orEmpty()
        val included = allProxies
            .filter { name -> filters == null || filters.any { it.containsMatchIn(name) } }
            .filterNot { name -> excluded.any { it.containsMatchIn(name) } }
        return listed + included
    }

    private fun typeOf(name: String, proxyTypes: Map<String, String>, groups: Set<String>): String = when {
        name in groups -> ""
        else -> proxyTypes[name] ?: BUILT_IN[name].orEmpty()
    }

    // Citrus filters are Go regexp2 patterns; the few a JVM regex cannot read leave the filter out.
    private fun regex(pattern: String): Regex? = try {
        Regex(pattern)
    } catch (e: IllegalArgumentException) {
        null
    }

    private fun load(content: String): Map<String, Any?>? {
        val settings = LoadSettings.builder()
            .setCodePointLimit(ContractPatterns.MAX_PROFILE_BYTES)
            .setAllowDuplicateKeys(true)
            .build()
        return try {
            Load(settings).loadFromString(content).asMap()
        } catch (e: YamlEngineException) {
            null
        }
    }

    /** A mapping with its YAML merge keys (`<<: *base`) applied, which the core's parser honours. */
    private fun Any?.asMap(): Map<String, Any?>? {
        val map = this as? Map<*, *> ?: return null
        val merged = LinkedHashMap<String, Any?>()
        when (val base = map[MERGE_KEY]) {
            is Map<*, *> -> base.asMap()?.let(merged::putAll)
            is List<*> -> base.forEach { item -> item.asMap()?.let(merged::putAll) }
        }
        map.forEach { (key, value) -> if (key is String && key != MERGE_KEY) merged[key] = value }
        return merged
    }

    private fun Map<String, Any?>.string(key: String): String? = this[key]?.toString()

    private fun Map<String, Any?>.list(key: String): List<Any?> = this[key] as? List<*> ?: emptyList()
}
