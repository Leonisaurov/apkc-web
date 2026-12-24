import android.media.AudioManager;
import android.media.Spatializer;

class FronteraApi32 {
    Spatializer obtener(AudioManager audio) {
        return audio.getSpatializer();
    }
}
