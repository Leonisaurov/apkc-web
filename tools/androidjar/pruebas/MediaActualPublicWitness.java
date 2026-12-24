// Compile-only declarations; never invoke Android services or hardware.
public final class MediaActualPublicWitness {
    android.media.MediaParser.ParsingException exception;
    long duration(android.media.MediaParser.SeekMap map) { return map.getDurationMicros(); }
    java.util.List<String> types(android.media.ApplicationMediaCapabilities caps) {
        return caps.getSupportedHdrTypes();
    }
}
