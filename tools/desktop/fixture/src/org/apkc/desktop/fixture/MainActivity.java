package org.apkc.desktop.fixture;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.text.Editable;
import android.text.TextWatcher;
import android.view.View;
import android.widget.*;
import java.util.List;

public final class MainActivity extends Activity {
  private ListView rows;
  private TextView count;
  private List<PackageInfo> packages;
  private ArrayAdapter adapter;
  @Override public void onCreate(Bundle state) {
    super.onCreate(state);
    setContentView(R.layout.main);
    PackageManager pm = getPackageManager();
    packages = pm.getInstalledPackages(0);
    rows = (ListView)findViewById(R.id.apps);
    count = (TextView)findViewById(R.id.count);
    ImageView icon=(ImageView)findViewById(R.id.icon);
    if(!packages.isEmpty()) { PackageInfo first=(PackageInfo)packages.get(0); icon.setImageDrawable(first.applicationInfo.loadIcon(pm)); }
    filter("");
    EditText search=(EditText)findViewById(R.id.search);
    search.addTextChangedListener(new TextWatcher() {
      public void beforeTextChanged(CharSequence s,int start,int count,int after) {}
      public void onTextChanged(CharSequence s,int start,int before,int count) { filter(s.toString()); }
      public void afterTextChanged(Editable e) {}
    });
    rows.setOnItemClickListener(new AdapterView.OnItemClickListener() {
      public void onItemClick(AdapterView parent,View view,int position,long id) {
        new AlertDialog.Builder(MainActivity.this).setTitle("Installed APK").setMessage(adapter.getItem(position).toString()).setNegativeButton("Cancel",null).setPositiveButton("OK",null).show();
      }
    });
  }
  private void filter(String search) {
    java.util.ArrayList<String> filtered = new java.util.ArrayList<String>();
    for(int i=0;i<packages.size();i++) {
      PackageInfo info=(PackageInfo)packages.get(i); String p=info.applicationInfo.packageName;
      if(p.contains(search)) filtered.add(p);
    }
    count.setText("COUNT="+filtered.size());
    adapter=new ArrayAdapter(this,R.layout.item,filtered);
    rows.setAdapter(adapter);
  }
}
