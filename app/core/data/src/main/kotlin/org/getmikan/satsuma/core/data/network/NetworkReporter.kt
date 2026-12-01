package org.getmikan.satsuma.core.data.network

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.conflate
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.map
import org.getmikan.satsuma.core.common.log.Logger
import org.getmikan.satsuma.core.data.error.attempt
import org.getmikan.satsuma.core.model.ContractPatterns
import org.getmikan.satsuma.core.model.NetworkReport
import org.getmikan.satsuma.core.model.PrivateDns
import org.getmikan.satsuma.core.model.PrivateDnsMode
import org.getmikan.satsuma.core.model.api.DaemonConnectionState
import org.getmikan.satsuma.core.model.api.SatsumaDaemonApi

/**
 * Tells satsumad the DNS servers and Private DNS of the default network (network.report): it
 * prefers them to dumpsys while they are fresh. LinkProperties need no location permission.
 */
class NetworkReporter(
    private val context: Context,
    private val api: SatsumaDaemonApi,
    private val logger: Logger,
) {
    /** Runs until cancelled: reports every change and again after every (re)connection. */
    suspend fun run() {
        val connected = api.connection.map { it is DaemonConnectionState.Connected }.distinctUntilChanged()
        combine(defaultNetworkReports(), connected) { report, isConnected -> report.takeIf { isConnected } }
            .filterNotNull()
            .collectLatest { report ->
                attempt(onFailure = { error -> logger.warn(TAG, "network report failed: ${error.javaClass.simpleName}") }) {
                    api.reportNetwork(report)
                }
            }
    }

    private fun defaultNetworkReports(): Flow<NetworkReport> = callbackFlow {
        val connectivity = context.getSystemService(ConnectivityManager::class.java)
        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onLinkPropertiesChanged(network: Network, linkProperties: LinkProperties) {
                reportOf(linkProperties)?.let { trySend(it) }
            }
        }
        connectivity.registerDefaultNetworkCallback(callback)
        awaitClose { connectivity.unregisterNetworkCallback(callback) }
    }.conflate().distinctUntilChanged()

    /** Null for a network without a usable interface name: the daemon accepts only exact names. */
    private fun reportOf(properties: LinkProperties): NetworkReport? {
        val name = properties.interfaceName?.takeIf { ContractPatterns.INTERFACE_PATTERN.matches(it) && !it.endsWith(WILDCARD) } ?: return null
        return NetworkReport(
            interfaceName = name,
            dnsServers = properties.dnsServers.mapNotNull { it.hostAddress?.substringBefore(ZONE_SEPARATOR) }.distinct().take(MAX_DNS_SERVERS),
            privateDns = privateDnsOf(properties),
        )
    }

    // LinkProperties cannot tell "off" from "automatic but not validated", so that case stays unknown.
    private fun privateDnsOf(properties: LinkProperties): PrivateDns {
        val hostname = properties.privateDnsServerName
        return when {
            hostname != null -> PrivateDns(PrivateDnsMode.HOSTNAME, hostname)
            properties.isPrivateDnsActive -> PrivateDns(PrivateDnsMode.OPPORTUNISTIC, "")
            else -> PrivateDns(PrivateDnsMode.UNKNOWN, "")
        }
    }

    private companion object {
        const val TAG = "NetworkReporter"
        const val ZONE_SEPARATOR = '%'

        /** Interface patterns end in *; a reported name is exact. */
        const val WILDCARD = '*'
        const val MAX_DNS_SERVERS = 16
    }
}
