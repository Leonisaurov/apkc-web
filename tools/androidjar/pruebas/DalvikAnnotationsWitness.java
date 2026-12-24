import dalvik.annotation.TestTarget;
import dalvik.annotation.TestTargetClass;

@TestTargetClass(DalvikAnnotationsWitness.class)
final class DalvikAnnotationsWitness {
    @TestTarget
    @interface Defaults {}

    @TestTarget(methodName="test", conceptName="argument types",
                methodArgs={String.class, int.class})
    @interface Explicit {}

    Class<?>[] types(TestTarget a) { return a.methodArgs(); }
    Class<?> subject(TestTargetClass a) { return a.value(); }
}
