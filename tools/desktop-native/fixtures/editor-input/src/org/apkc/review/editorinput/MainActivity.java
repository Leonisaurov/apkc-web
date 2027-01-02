package org.apkc.review.editorinput;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.widget.EditText;
import android.widget.TextView;
public class MainActivity extends Activity {
 EditText first;
 EditText second;
 TextView result;
 public void onCreate(Bundle b) {
   super.onCreate(b);
   setContentView(R.layout.main);
   first=(EditText)findViewById(R.id.first);
   second=(EditText)findViewById(R.id.second);
   result=(TextView)findViewById(R.id.result);
 }
 public void parent(View v) {result.setText("PARENT");}
 public void save(View v) {result.setText(first.getText().toString()+"|"+second.getText().toString());}
}
