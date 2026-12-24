import android.annotation.SuppressLint;
import android.annotation.TargetApi;

@TargetApi(27)
@SuppressLint({"TestAnnotation", "OtherTestAnnotation"})
final class LintAnnotationsWitness {
    @SuppressLint("TestParameter")
    private int field;

    @TargetApi(28)
    void read(@SuppressLint("TestArgument") String value) {
        field = value.length();
    }
}
