import android.graphics.Paint;
class PaintEnumCompareBad {
    int invalid() { return Paint.Style.FILL.compareTo(Paint.Cap.ROUND); }
}
