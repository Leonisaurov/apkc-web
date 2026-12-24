import android.graphics.Paint;
class PaintEnumCtorBad {
    Paint.Style invalid() { return new Paint.Style(1); }
}
