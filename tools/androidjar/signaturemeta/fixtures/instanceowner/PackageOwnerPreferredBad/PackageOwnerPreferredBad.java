import android.content.ComponentName;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import java.util.List;
class PackageOwnerPreferredBad {
    int wrong(PackageManager manager, List<PackageInfo> bad, List<ComponentName> target) {
        return manager.getPreferredActivities(bad, target, "example");
    }
}
