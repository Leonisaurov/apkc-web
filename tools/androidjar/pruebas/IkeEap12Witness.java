// Testigo de compilación de firmas públicas; nunca se ejecutan los stubs.
import android.net.eap.EapSessionConfig;
import android.net.ipsec.ike.IkeSessionConfiguration;
import android.net.ipsec.ike.exceptions.IkeException;

final class IkeEap12Witness {
    static EapSessionConfig config(byte[] identity) {
        return new EapSessionConfig.Builder().setEapIdentity(identity).build();
    }

    static boolean extension(IkeSessionConfiguration config) throws IkeException {
        return config.isIkeExtensionEnabled(IkeSessionConfiguration.EXTENSION_TYPE_MOBIKE);
    }
}
