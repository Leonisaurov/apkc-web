import android.app.role.RoleManager;
import android.app.sdksandbox.AppOwnedSdkSandboxInterface;

final class App35Witness {
    String cartera() {
        return RoleManager.ROLE_WALLET;
    }

    long version(AppOwnedSdkSandboxInterface sdk) {
        return sdk.getVersion();
    }
}
