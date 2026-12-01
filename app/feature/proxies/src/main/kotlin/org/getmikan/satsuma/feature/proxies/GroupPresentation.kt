package org.getmikan.satsuma.feature.proxies

import org.getmikan.satsuma.core.data.proxies.ProxyGroup
import org.getmikan.satsuma.core.data.proxies.ProxyMember
import org.getmikan.satsuma.core.datastore.ProxySortOrder

/** What the list shows of a group: search hits only, in the chosen order, with fresh delays. */
internal object GroupPresentation {
    fun visible(groups: List<ProxyGroup>, query: String, order: ProxySortOrder, tested: Map<String, Int?>): List<ProxyGroup> {
        val needle = query.trim()
        return groups.mapNotNull { group ->
            val members = group.members
                .map { member -> if (member.name in tested) member.copy(delay = tested[member.name]) else member }
                .filter { needle.isEmpty() || group.name.contains(needle, ignoreCase = true) || it.name.contains(needle, ignoreCase = true) }
            if (members.isEmpty() && !group.name.contains(needle, ignoreCase = true)) null else group.copy(members = sorted(members, order))
        }
    }

    private fun sorted(members: List<ProxyMember>, order: ProxySortOrder): List<ProxyMember> = when (order) {
        ProxySortOrder.PROFILE -> members
        ProxySortOrder.NAME -> members.sortedBy { it.name.lowercase() }
        ProxySortOrder.DELAY -> members.sortedWith(compareBy<ProxyMember> { it.delay == null }.thenBy { it.delay ?: 0 })
    }
}
