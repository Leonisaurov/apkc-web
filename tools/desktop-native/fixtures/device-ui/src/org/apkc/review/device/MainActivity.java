package org.apkc.review.device;
import android.app.Activity;
import android.os.Bundle;
import android.widget.TextView;
public class MainActivity extends Activity {
 @Override public void onCreate(Bundle saved){
  super.onCreate(saved);
  setContentView(R.layout.main);
  TextView result = (TextView) findViewById(R.id.result);
  if (getPackageManager().hasSystemFeature("android.hardware.type.watch")) result.setText("WATCH"); else result.setText("NO WATCH");
 }
}
