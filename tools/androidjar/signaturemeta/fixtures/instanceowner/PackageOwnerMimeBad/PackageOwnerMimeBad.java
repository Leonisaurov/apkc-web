import android.content.pm.PackageManager;
import java.util.Set;
class PackageOwnerMimeBad {
    void wrong(PackageManager manager, Set<Integer> types) {
        manager.setMimeGroup("example", types);
    }
}
