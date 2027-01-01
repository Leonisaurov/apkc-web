package main

import (
	"strings"
	"testing"
)

// Generic return is inferred from the actual Class<T> argument; the JVM
// invocation returns Object, and the constructor receives the proven T.
const fuenteServicioGenerico = `import android.app.Activity;
import android.bluetooth.BluetoothManager;
public class HostService extends Activity {
    public ServiceBox make(){ return new ServiceBox(getSystemService(BluetoothManager.class)); }
}
class ServiceBox {
    public ServiceBox(BluetoothManager manager) {}
}`

func TestServicioAndroidGenericoImplicitoConstructor(t *testing.T) {
	salida, err := compilarProyectoJava([]fuenteJava{{nombre: "src/HostService.java", contenido: fuenteServicioGenerico}}, jarDelSDK(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(salida) != 2 {
		t.Fatalf("clases %d", len(salida))
	}
	bad := strings.Replace(fuenteServicioGenerico, "BluetoothManager.class", "String.class", 1)
	if _, err := compilarProyectoJava([]fuenteJava{{nombre: "src/HostService.java", contenido: bad}}, jarDelSDK(t)); err == nil {
		t.Fatal("Class<String> no puede satisfacer constructor BluetoothManager")
	}
}
