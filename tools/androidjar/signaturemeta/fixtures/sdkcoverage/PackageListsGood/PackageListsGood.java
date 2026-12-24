import android.content.Intent;
import android.content.pm.ApplicationInfo;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
class PackageListsGood {
    ApplicationInfo app(PackageManager manager) { return manager.getInstalledApplications(0).get(0); }
    PackageInfo pkg(PackageManager manager) { return manager.getInstalledPackages(0).get(0); }
    ResolveInfo activity(PackageManager manager, Intent intent) { return manager.queryIntentActivities(intent, 0).get(0); }
}
