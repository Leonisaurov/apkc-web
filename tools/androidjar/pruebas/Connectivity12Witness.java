// Testigos de compilación del API modular y del tipo anidado usado por Wi-Fi.
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkInfo;
import android.net.wifi.SupplicantState;
import android.net.wifi.WifiInfo;

final class Connectivity12Witness {
    static Network active(ConnectivityManager manager) {
        return manager.getActiveNetwork();
    }

    static NetworkInfo.DetailedState wifiState(SupplicantState state) {
        return WifiInfo.getDetailedStateOf(state);
    }
}
