import android.net.wifi.WifiManager;
import android.net.wifi.WifiNetworkSuggestion;
import android.net.wifi.aware.WifiAwareManager;
import android.net.wifi.p2p.WifiP2pManager;

final class Wifi35Witness {
    boolean capacidades(WifiManager wifi, WifiAwareManager aware, WifiP2pManager p2p) {
        return wifi.isAggressiveRoamingModeSupported()
            && aware.isAvailable()
            && p2p.isChannelConstrainedDiscoverySupported();
    }

    int cancelacion() { return WifiP2pManager.GROUP_CREATION_FAILURE_REASON_CONNECTION_CANCELLED; }

    WifiNetworkSuggestion.Builder wifi7(WifiNetworkSuggestion.Builder builder) {
        return builder.setWifi7Enabled(true);
    }
}
