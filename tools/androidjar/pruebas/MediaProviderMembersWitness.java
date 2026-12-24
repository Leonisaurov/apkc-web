// Compile-only metadata name references, never access media or services.
public final class MediaProviderMembersWitness {
    String mimeColumn() { return android.provider.MediaStore.MediaColumns.MIME_TYPE; }
    String volumeName() { return android.provider.MediaStore.VOLUME_EXTERNAL; }
}
