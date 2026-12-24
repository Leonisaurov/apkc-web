import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.bluetooth.BluetoothServerSocket;
import android.bluetooth.BluetoothSocket;
import android.graphics.Paint;
import java.io.IOException;
import java.util.UUID;

class DibujoBluetooth {
    void contorno(Paint paint) {
        paint.setStyle(Paint.Style.STROKE);
    }

    BluetoothSocket conectar(BluetoothAdapter adapter, String address, UUID id) throws IOException {
        BluetoothDevice device = adapter.getRemoteDevice(address);
        return device.createRfcommSocketToServiceRecord(id);
    }

    BluetoothServerSocket escuchar(BluetoothAdapter adapter, UUID id) throws IOException {
        return adapter.listenUsingRfcommWithServiceRecord("Chat", id);
    }
}
