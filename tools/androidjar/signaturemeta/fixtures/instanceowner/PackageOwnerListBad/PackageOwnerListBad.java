import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import java.util.List;
class PackageOwnerListBad {
    List<ResolveInfo> wrong(PackageManager manager) { return manager.getInstalledPackages(0); }
}
