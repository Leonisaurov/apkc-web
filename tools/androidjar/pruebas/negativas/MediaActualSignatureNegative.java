// MediaParser.SeekMap has no overload accepting String.
public final class MediaActualSignatureNegative {
    long duration(android.media.MediaParser.SeekMap map) { return map.getDurationMicros("bad"); }
}
