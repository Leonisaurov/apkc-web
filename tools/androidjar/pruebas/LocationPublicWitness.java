import android.location.GnssStatus;
import android.location.LocationRequest;

final class LocationPublicWitness {
    LocationRequest solicitud() {
        return new LocationRequest.Builder(1_000L)
            .setMinUpdateDistanceMeters(2.0f)
            .setMaxUpdates(3)
            .build();
    }

    int satelites(GnssStatus estado) {
        return estado.getSatelliteCount();
    }
}
