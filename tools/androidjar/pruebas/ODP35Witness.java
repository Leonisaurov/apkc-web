import android.adservices.ondevicepersonalization.IsolatedServiceException;
import android.adservices.ondevicepersonalization.OnDevicePersonalizationException;

final class ODP35Witness {
    IsolatedServiceException ejemplo() {
        return new IsolatedServiceException(1);
    }

    int codigo(OnDevicePersonalizationException excepcion) {
        return excepcion.getErrorCode();
    }
}
