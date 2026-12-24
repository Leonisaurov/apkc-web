import android.content.ComponentName;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.ApplicationInfo;
import android.content.pm.InstrumentationInfo;
import android.content.pm.ModuleInfo;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.PermissionGroupInfo;
import android.content.pm.PermissionInfo;
import android.content.pm.ProviderInfo;
import android.content.pm.ResolveInfo;
import android.content.pm.SharedLibraryInfo;
import java.util.List;
import java.util.Set;
class PackageOwnerGood {
    void common(PackageManager manager, Intent intent, ComponentName component,
                List<IntentFilter> filters, List<ComponentName> activities)
            throws PackageManager.NameNotFoundException {
        PermissionGroupInfo group = manager.getAllPermissionGroups(0).get(0);
        ApplicationInfo application = manager.getInstalledApplications(0).get(0);
        ModuleInfo module = manager.getInstalledModules(0).get(0);
        PackageInfo pkg = manager.getInstalledPackages(0).get(0);
        PackageInfo holding = manager.getPackagesHoldingPermissions(new String[0], 0).get(0);
        int preferred = manager.getPreferredActivities(filters, activities, "example");
        PackageInfo preferredPackage = manager.getPreferredPackages(0).get(0);
        SharedLibraryInfo library = manager.getSharedLibraries(0).get(0);
        Set<String> allowed = manager.getWhitelistedRestrictedPermissions("example", 0);
        String name = allowed.iterator().next();
        ResolveInfo receiver = manager.queryBroadcastReceivers(intent, 0).get(0);
        ProviderInfo provider = manager.queryContentProviders("example", 0, 0).get(0);
        InstrumentationInfo instrumentation = manager.queryInstrumentation("example", 0).get(0);
        ResolveInfo activity = manager.queryIntentActivities(intent, 0).get(0);
        ResolveInfo options = manager.queryIntentActivityOptions(component, new Intent[0], intent, 0).get(0);
        ResolveInfo content = manager.queryIntentContentProviders(intent, 0).get(0);
        ResolveInfo service = manager.queryIntentServices(intent, 0).get(0);
        PermissionInfo permission = manager.queryPermissionsByGroup("example", 0).get(0);
    }
}
