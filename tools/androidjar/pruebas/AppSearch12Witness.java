// Testigo de compilación de firmas públicas, no del servicio en ejecución.
import android.app.appsearch.AppSearchSchema;
import android.app.appsearch.SearchSpec;
import android.app.appsearch.SetSchemaRequest;

final class AppSearch12Witness {
    static SetSchemaRequest request(String type) {
        AppSearchSchema schema = new AppSearchSchema.Builder(type).build();
        return new SetSchemaRequest.Builder().addSchemas(schema).build();
    }

    static SearchSpec filter(String type) {
        return new SearchSpec.Builder().addFilterSchemas(type).build();
    }
}
