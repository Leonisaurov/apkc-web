package org.apkc.review.counter;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.widget.TextView;
public class MainActivity extends Activity {
 int count=0;
 TextView total;
 public void onCreate(Bundle b){super.onCreate(b);setContentView(R.layout.main);total=(TextView)findViewById(R.id.total);}
 public void pulse(View v){count=count+1;total.setText("Pulsos: "+count);}
}
