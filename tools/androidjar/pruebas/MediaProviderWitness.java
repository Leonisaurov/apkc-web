// Comprueba la firma pública sin abrir archivos ni enviar peticiones a Android.
final class MediaProviderWitness {
    static android.app.PendingIntent writeRequest(
            android.content.ContentResolver resolver,
            java.util.Collection<android.net.Uri> selection) {
        return android.provider.MediaStore.createWriteRequest(resolver, selection);
    }
}
