import android.graphics.Paint;
class PaintEnumHiddenDirectBad {
    static int invalid(Paint.Style style) { return style.nativeInt; }
}
