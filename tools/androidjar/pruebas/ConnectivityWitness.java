// Referencias de compilación; no necesita red ni se ejecuta.
final class ConnectivityWitness {
    static android.net.Network active(android.net.ConnectivityManager manager) {
        return manager.getActiveNetwork();
    }

    static android.app.usage.NetworkStats.Bucket bucket(android.app.usage.NetworkStats stats) {
        android.app.usage.NetworkStats.Bucket entry = new android.app.usage.NetworkStats.Bucket();
        return stats.getNextBucket(entry) ? entry : null;
    }
}
