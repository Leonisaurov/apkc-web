// Verifica compilación, no usa servicios de plataforma en tiempo de ejecución.
import android.app.role.RoleManager;
import android.graphics.ColorMatrix;
import android.util.StatsLog;

final class PlatformModules12Witness {
    static ColorMatrix identity() {
        return new ColorMatrix();
    }

    static boolean role(RoleManager manager, String name) {
        return manager.isRoleAvailable(name);
    }

    static Class<?> statsType() {
        return StatsLog.class;
    }
}
