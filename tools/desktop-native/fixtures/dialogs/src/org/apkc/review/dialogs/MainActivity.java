package org.apkc.review.dialogs;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.DialogInterface;
import android.os.Bundle;
import android.view.View;
import android.widget.TextView;
import java.io.FileInputStream;
import java.io.IOException;

public final class MainActivity extends Activity {
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        setContentView(R.layout.main);
    }
    private void result(String value) {
        TextView target = (TextView)findViewById(R.id.result); target.setText(value);
    }
    public void cancelable(View view) { show("Can cancel", true, true); }
    public void locked(View view) { show("Locked", false, false); }
    public void backOnly(View view) { show("Back only", true, false); }
    public void background(View view) { result("BACKGROUND CLICK"); }
    public void hostFile(View view) {
        try {
            FileInputStream in = new FileInputStream("/proc/self/status");
            int value = in.read();
            in.close();
            result("HOST READ " + value);
        } catch (IOException denied) { result("HOST READ DENIED"); }
    }
    private void show(String title, boolean cancelable, boolean outside) {
        AlertDialog d = new AlertDialog.Builder(this)
            .setTitle(title).setMessage("Guest fixture message")
            .setPositiveButton("Accept", new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog, int which) { result("ACCEPT "+which); }
            }).setNegativeButton("Reject", new DialogInterface.OnClickListener() {
                public void onClick(DialogInterface dialog, int which) { result("REJECT "+which); }
            }).create();
        d.setCancelable(cancelable);
        d.setCanceledOnTouchOutside(outside);
        d.setOnCancelListener(new DialogInterface.OnCancelListener() {
            public void onCancel(DialogInterface dialog) { result("GUEST CANCEL"); }
        });
        d.show();
    }
}
