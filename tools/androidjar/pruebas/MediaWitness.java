// Comprueba firmas públicas nuevas sin inicializar Android ni decodificar archivos.
final class MediaWitness {
    static android.media.ApplicationMediaCapabilities capabilities() {
        return new android.media.ApplicationMediaCapabilities.Builder()
                .addSupportedVideoMimeType("video/avc")
                .build();
    }
}
