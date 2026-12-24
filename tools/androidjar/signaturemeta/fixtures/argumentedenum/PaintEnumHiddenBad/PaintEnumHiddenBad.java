import android.graphics.Paint;
class PaintEnumHiddenBad {
    int invalid() { return Paint.Style.FILL.nativeInt; }
}
