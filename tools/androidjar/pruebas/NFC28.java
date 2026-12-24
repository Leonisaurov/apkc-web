import android.nfc.Tag;
import android.nfc.tech.*;
import java.io.IOException;

// SDK de compilación: comprobar métodos invocables en los tipos concretos,
// no un cast a TagTechnology ni incluir la clase base interna de AOSP.
final class NFC28 {
    static boolean isoDep(IsoDep t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean classic(MifareClassic t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean ultra(MifareUltralight t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean ndef(Ndef t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean format(NdefFormatable t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean a(NfcA t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean b(NfcB t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean barcode(NfcBarcode t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean f(NfcF t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean v(NfcV t) throws IOException { t.connect(); boolean ok=t.isConnected(); Tag g=t.getTag(); t.close(); return ok&&g!=null; }
    static boolean catchIO(NfcA t) {
        try { t.connect(); t.close(); return true; }
        catch (IOException expected) { return false; }
    }
}
