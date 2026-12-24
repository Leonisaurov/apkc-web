// A nonexistent field must fail compilation.
public final class ConnectivityMembersNegative {
    Object missing() { return android.net.ConnectivityDiagnosticsManager.ConnectivityReport.NO_SUCH_FIELD; }
}
