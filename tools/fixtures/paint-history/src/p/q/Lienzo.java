package p.q;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.view.View;
public class Lienzo extends View {
    public Lienzo(Context ctx) { super(ctx); }
    protected void onDraw(Canvas c) {
        Paint p = new Paint();
        c.drawColor(0xFF102030);
        p.setColor(0xFFCC1933);
        p.setStrokeWidth(12f);
        c.drawRect(0f, 20f, 40f, 60f, p);
        p.setStyle(Paint.Style.STROKE);
        p.setStrokeWidth(0f);
        p.setColor(0xFF22EE44);
        c.drawCircle(75f, 40f, 20f, p);
        p.setStyle(Paint.Style.FILL_AND_STROKE);
        p.setStrokeWidth(12f);
        p.setStrokeWidth(-7f);
        p.setColor(0x804080E0);
        c.drawCircle(135f, 40f, 20f, p);
        p.setStyle(Paint.Style.FILL);
        p.setColor(0xFFAABB11);
        c.drawRect(170f, 20f, 210f, 60f, p);
    }
}
