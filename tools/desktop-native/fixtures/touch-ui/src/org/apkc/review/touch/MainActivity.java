package org.apkc.review.touch;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.view.MotionEvent;
import android.widget.TextView;
import android.widget.LinearLayout;
public final class MainActivity extends Activity {
 public void onCreate(Bundle saved){
  super.onCreate(saved);
  LinearLayout layout=new LinearLayout(this);layout.setOrientation(LinearLayout.VERTICAL);
  final TextView result=new TextView(this);result.setText("Ready");
  layout.addView(result,new LinearLayout.LayoutParams(-1,48));
  View target=new View(this);target.setBackgroundColor(0xff64b5f6);
  target.setOnTouchListener(new View.OnTouchListener(){
   public boolean onTouch(View view,MotionEvent e){
    if (e.getAction()==MotionEvent.ACTION_UP){result.setText("DRAG END");}
    return true;
   }
  });
  layout.addView(target,new LinearLayout.LayoutParams(-1,180));
  setContentView(layout);
 }
}
