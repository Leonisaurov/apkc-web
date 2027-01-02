package org.apkc.review.parity;
import android.app.Activity;
import android.app.Dialog;
import android.os.Bundle;
import android.view.Menu;
import android.view.MenuItem;
import android.view.View;
import android.widget.EditText;
import android.widget.TextView;
import android.widget.Toast;

public final class MainActivity extends Activity {
    public void onCreate(Bundle state){super.onCreate(state);setContentView(R.layout.main);}
    private void result(String value){TextView t=(TextView)findViewById(R.id.result);t.setText(value);}
    public void clearText(View v){result("");}
    public void bottom(View v){result("BOTTOM EVENT");Toast.makeText(this,"Bottom pressed",Toast.LENGTH_SHORT).show();}
    public boolean onCreateOptionsMenu(Menu menu){menu.add(0,7,0,"Real option");return true;}
    public boolean onOptionsItemSelected(MenuItem item){result("MENU EVENT");Toast.makeText(this,"Menu pressed",Toast.LENGTH_SHORT).show();return true;}
    public void openDialog(View v){
        final Dialog d=new Dialog(this);
        d.setContentView(R.layout.dialog);
        d.setCancelable(true);
        d.setCanceledOnTouchOutside(true);
        final EditText field=(EditText)d.findViewById(R.id.dialog_field);
        d.findViewById(R.id.dialog_done).setOnClickListener(new View.OnClickListener(){
          public void onClick(View vv){result(field.getText().toString());d.dismiss();}
        });
        d.show();
    }
}
