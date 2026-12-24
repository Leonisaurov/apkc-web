import android.content.pm.PackageManager;
import java.util.Set;
class PackageOwnerMimeGood {
    String mime(PackageManager manager, Set<String> types) {
        manager.setMimeGroup("example", types);
        return manager.getMimeGroup("example").iterator().next();
    }
}
