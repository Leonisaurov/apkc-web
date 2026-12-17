// Inspecciona el tipo en compilación, no abre conexiones ni ejecuta los stubs.
import android.net.ssl.SSLEngines;
import android.net.ssl.SSLSockets;
import javax.net.ssl.SSLEngine;
import javax.net.ssl.SSLSocket;

final class Conscrypt12Witness {
    static boolean accepts(SSLEngine engine, SSLSocket socket) {
        return SSLEngines.isSupportedEngine(engine) && SSLSockets.isSupportedSocket(socket);
    }
}
