import android.net.Uri;
import android.os.Bundle;
import android.provider.CloudMediaProvider;
import android.provider.MediaStore;

final class MediaProviderActualWitness {
    Uri descargas() {
        return MediaStore.Downloads.EXTERNAL_CONTENT_URI;
    }

    Bundle coleccion(CloudMediaProvider proveedor, Bundle filtro) {
        return proveedor.onGetMediaCollectionInfo(filtro);
    }
}
