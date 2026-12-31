package org.apkc.fixture.visual;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.widget.Button;
public class Entry extends Activity {
 public void onCreate(Bundle state) {
  super.onCreate(state);
  setContentView(R.layout.main);
  final Button b = (Button)findViewById(R.id.tap);
  b.setOnClickListener(new View.OnClickListener() {
   public void onClick(View v) { b.setText("Tapped"); }
  });
 }
}
