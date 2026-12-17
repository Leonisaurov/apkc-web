import java.util.concurrent.Executor;
import android.app.usage.NetworkStatsManager;
import android.content.Context;
import android.net.ConnectivityManager;
import android.net.http.HttpEngine;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;

final class Connectivity34Witness {
    HttpEngine http(Context context) {
        return new HttpEngine.Builder(context).setEnableHttp2(true).build();
    }

    void red(ConnectivityManager manager, ConnectivityManager.NetworkCallback callback) {
        manager.registerDefaultNetworkCallback(callback);
    }

    void dns(NsdManager manager, NsdServiceInfo info, Executor executor,
             NsdManager.ServiceInfoCallback callback) {
        manager.registerServiceInfoCallback(info, executor, callback);
    }

    void estadisticas(NetworkStatsManager manager, NetworkStatsManager.UsageCallback callback) {
        manager.unregisterUsageCallback(callback);
    }
}
