// La referencia al tipo anidado exacto vincula dos módulos públicos opcionales.
final class ConnectivityWifiWitness {
    static android.net.NetworkInfo.DetailedState state(android.net.wifi.SupplicantState state) {
        return android.net.wifi.WifiInfo.getDetailedStateOf(state);
    }
}
