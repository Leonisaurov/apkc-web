package org.apkc.review.swap;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.widget.TextView;
public class MainActivity extends Activity {
 public void onCreate(Bundle saved){super.onCreate(saved);setContentView(R.layout.main);run(null);}
 public String value(){return "Original code";}
 public void run(View v){TextView t=(TextView)findViewById(R.id.result);t.setText(value());}
}
