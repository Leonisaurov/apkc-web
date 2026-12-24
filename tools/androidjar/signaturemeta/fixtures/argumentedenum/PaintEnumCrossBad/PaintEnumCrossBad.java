import android.graphics.Paint;
class PaintEnumCrossBad {
    Paint.Style invalid() { return (Paint.Style) Paint.Cap.ROUND; }
}
