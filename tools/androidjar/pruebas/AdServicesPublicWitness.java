import android.adservices.exceptions.AdServicesException;

final class AdServicesPublicWitness {
    AdServicesException ejemplo() {
        return new AdServicesException("fixture");
    }
}
