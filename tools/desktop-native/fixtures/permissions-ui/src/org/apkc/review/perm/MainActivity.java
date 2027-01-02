package org.apkc.review.perm;
import android.app.Activity;
import android.os.Bundle;
import android.content.pm.PackageManager;
import android.view.View;
import android.widget.TextView;
import android.util.Log;
public final class MainActivity extends Activity {
 public void onCreate(Bundle saved){super.onCreate(saved);setContentView(R.layout.main);check(null);}
 public void check(View v){
  TextView t=(TextView)findViewById(R.id.result);
  String state="DENIED";
  if (checkSelfPermission("android.permission.READ_EXTERNAL_STORAGE")==PackageManager.PERMISSION_GRANTED) { state="GRANTED"; }
  t.setText(state);Log.i("PermissionFixture",state);
 }
}
