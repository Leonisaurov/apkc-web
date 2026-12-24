import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
class PackageOwnerReturnBad {
    ResolveInfo wrong(PackageManager manager) { return manager.getInstalledApplications(0).get(0); }
}
