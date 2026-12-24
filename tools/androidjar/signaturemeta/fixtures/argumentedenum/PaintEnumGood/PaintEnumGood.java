import android.graphics.Paint;
class PaintEnumGood {
    static Paint.Style style(Object value) {
        Paint.Style[] values = Paint.Style.values();
        Paint.Style named = Paint.Style.valueOf("STROKE");
        Enum<Paint.Style> asEnum = named;
        Comparable<Paint.Style> comparable = asEnum;
        if (comparable.compareTo(values[0]) == 0) return (Paint.Style) value;
        return named;
    }
    static int other(Paint p) {
        p.setStyle(Paint.Style.STROKE);
        p.setStrokeCap(Paint.Cap.ROUND);
        p.setStrokeJoin(Paint.Join.BEVEL);
        p.setTextAlign(Paint.Align.CENTER);
        Paint.Cap[] caps = Paint.Cap.values();
        Paint.Join[] joins = Paint.Join.values();
        Paint.Align[] aligns = Paint.Align.values();
        return Paint.Cap.valueOf("ROUND").compareTo(caps[0])
            + Paint.Join.valueOf("BEVEL").compareTo(joins[0])
            + Paint.Align.valueOf("CENTER").compareTo(aligns[0]);
    }
}
