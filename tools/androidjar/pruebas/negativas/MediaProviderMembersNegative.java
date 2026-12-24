// Referencing a nonexistent constant must fail.
public final class MediaProviderMembersNegative {
    String invalid() { return android.provider.MediaStore.MediaColumns.NONEXISTENT; }
}
