import android.net.wifi.WifiInfo;
import android.net.wifi.WifiManager;
import android.net.wifi.p2p.WifiP2pManager;

class WifiWitness {
    WifiInfo observar(WifiManager wifi) { return wifi.getConnectionInfo(); }
    void pares(WifiP2pManager p2p, WifiP2pManager.Channel canal,
               WifiP2pManager.PeerListListener listener) {
        p2p.requestPeers(canal, listener);
    }
}
