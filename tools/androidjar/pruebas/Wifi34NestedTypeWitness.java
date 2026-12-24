// Compile-only enum type conversion, no access to devices or network.
public final class Wifi34NestedTypeWitness {
    android.net.NetworkInfo.DetailedState kind(android.net.wifi.SupplicantState state) {
        return android.net.wifi.WifiInfo.getDetailedStateOf(state);
    }
}
