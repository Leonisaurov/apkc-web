import android.view.ViewDebug;
import java.lang.annotation.Retention;
import java.lang.annotation.Target;
import java.util.Arrays;

final class ViewDebugAnnotationsWitness {
    @ViewDebug.ExportedProperty(mapping = @ViewDebug.IntToString(from = 7, to = "seven"))
    @ViewDebug.CapturedViewProperty
    public int value = 7;

    public static void main(String[] args) throws Exception {
        java.lang.reflect.Field f = ViewDebugAnnotationsWitness.class.getField("value");
        ViewDebug.ExportedProperty e = f.getAnnotation(ViewDebug.ExportedProperty.class);
        ViewDebug.CapturedViewProperty c = f.getAnnotation(ViewDebug.CapturedViewProperty.class);
        if (e == null || c == null || e.resolveId() || e.deepExport() || e.formatToHexString()
            || e.hasAdjacentMapping() || c.retrieveReturn() || !e.prefix().isEmpty()
            || !e.category().isEmpty() || e.indexMapping().length != 0 || e.flagMapping().length != 0
            || e.mapping().length != 1 || e.mapping()[0].from() != 7 || !e.mapping()[0].to().equals("seven")
            || !Boolean.TRUE.equals(ViewDebug.FlagToString.class.getMethod("outputIf").getDefaultValue())
            || ViewDebug.FlagToString.class.getMethod("mask").getDefaultValue() != null
            || ViewDebug.ExportedProperty.class.getAnnotation(Retention.class).value()
                  != java.lang.annotation.RetentionPolicy.RUNTIME
            || !Arrays.equals(ViewDebug.ExportedProperty.class.getAnnotation(Target.class).value(),
                  new java.lang.annotation.ElementType[]{java.lang.annotation.ElementType.FIELD,
                                                        java.lang.annotation.ElementType.METHOD})) {
            throw new AssertionError("annotation values, retention or targets differ");
        }
        System.out.println("ViewDebug annotation metadata and defaults match");
    }
}
