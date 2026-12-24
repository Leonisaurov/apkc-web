import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.nsd.DiscoveryRequest;

final class Connectivity35Witness {
    Network red(DiscoveryRequest solicitud) {
        return solicitud.getNetwork();
    }

    boolean local(NetworkCapabilities capacidades) {
        return capacidades.hasCapability(NetworkCapabilities.NET_CAPABILITY_LOCAL_NETWORK);
    }
}
