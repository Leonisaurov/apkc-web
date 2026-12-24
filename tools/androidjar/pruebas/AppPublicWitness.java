import android.app.role.RoleManager;
import android.app.sdksandbox.SandboxedSdk;
import android.app.sdksandbox.SdkSandboxManager;
import android.content.Intent;
import android.content.pm.SharedLibraryInfo;

final class AppPublicWitness {
    boolean disponible(RoleManager roles) {
        return roles.isRoleAvailable(RoleManager.ROLE_HOME);
    }

    Intent solicitud(RoleManager roles) {
        return roles.createRequestRoleIntent(RoleManager.ROLE_NOTES);
    }

    SharedLibraryInfo biblioteca(SandboxedSdk sdk) {
        return sdk.getSharedLibraryInfo();
    }

    int estado() {
        return SdkSandboxManager.getSdkSandboxState();
    }
}
