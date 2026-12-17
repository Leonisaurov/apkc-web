// Solo prueba compilación; no ejecuta servicios de Android.
final class PlatformModulesWitness {
    static Class<?>[] types() {
        return new Class<?>[]{
            android.graphics.ColorMatrix.class, android.util.StatsLog.class,
            android.app.role.RoleManager.class, android.os.ext.SdkExtensions.class,
            android.adservices.AdServicesVersion.class, android.app.sdksandbox.SdkSandboxManager.class,
        };
    }
}
