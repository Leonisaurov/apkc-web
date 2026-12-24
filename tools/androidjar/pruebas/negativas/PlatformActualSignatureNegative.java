// Nonexistent overload for the public ColorMatrix array getter.
public final class PlatformActualSignatureNegative {
    float[] values(android.graphics.ColorMatrix matrix) { return matrix.getArray(1); }
}
