package org.apkc.review.nested;
import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.widget.TextView;
public class MainActivity extends Activity {
 int parent=0; int child=0;
 TextView result;
 public void onCreate(Bundle b){super.onCreate(b);setContentView(R.layout.main);result=(TextView)findViewById(R.id.result);}
 void update(){result.setText("Parent: "+parent+"; Child: "+child);}
 public void parentClick(View v){parent=parent+1;update();}
 public void childClick(View v){child=child+1;update();}
}
