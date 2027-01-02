package org.apkc.review.parity;
import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.view.View;
import android.util.AttributeSet;
public final class Drawing extends View {
    public Drawing(Context c){super(c);}
    public Drawing(Context c, AttributeSet attrs){super(c,attrs);}
    protected void onDraw(Canvas canvas){
        Paint p=new Paint();canvas.drawColor(0xffeeeeee);
        p.setColor(0xff336699);p.setStrokeWidth(4f);
        canvas.drawLine(8f,8f,130f,30f,p);
        p.setStyle(Paint.Style.FILL);p.setColor(0xff228855);
        canvas.drawRect(10f,42f,90f,110f,p);
        p.setColor(0xffdd9922);canvas.drawCircle(145f,76f,25f,p);
        p.setColor(0xff202020);p.setTextSize(18f);canvas.drawText("Canvas DEX",185f,80f,p);
    }
}
