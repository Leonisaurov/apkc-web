import java.util.List;
import java.util.concurrent.Executor;
import android.health.connect.HealthConnectManager;
import android.health.connect.datatypes.StepsRecord;
import android.os.OutcomeReceiver;

final class HealthPublicWitness {
    long pasos(StepsRecord steps) { return steps.getCount(); }

    void agrega(HealthConnectManager manager,
                List<android.health.connect.datatypes.Record> rows, Executor executor,
                OutcomeReceiver receiver) {
        manager.insertRecords(rows, executor, receiver);
    }
}
