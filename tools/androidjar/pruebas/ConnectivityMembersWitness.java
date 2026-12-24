// Compile-only type metadata, never use networking or services.
public final class ConnectivityMembersWitness {
    Object typeMetadata() { return android.net.ConnectivityDiagnosticsManager.ConnectivityReport.CREATOR; }
}
