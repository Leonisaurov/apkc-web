import android.content.pm.PackageManager;
import java.util.Set;
class PackageOwnerSetBad {
    Set<Integer> wrong(PackageManager manager) {
        return manager.getWhitelistedRestrictedPermissions("example", 0);
    }
}
