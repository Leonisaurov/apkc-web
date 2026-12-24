import android.bluetooth.BluetoothAdapter;
import android.graphics.Paint;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.text.Editable;
import android.widget.EditText;
class CoreDescriptorGood {
    BluetoothAdapter adapter() { return BluetoothAdapter.getDefaultAdapter(); }
    Paint.Style style() { return Paint.Style.STROKE; }
    Intent configure(Intent input) { return input.setType("text/plain"); }
    PackageInfo info(PackageManager manager) throws PackageManager.NameNotFoundException {
        return manager.getPackageInfo("example", 0);
    }
    Editable text(EditText value) { return value.getText(); }
}
