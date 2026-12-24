import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
class PackageListsBad {
    ResolveInfo wrong(PackageManager manager) { return manager.getInstalledApplications(0).get(0); }
}
