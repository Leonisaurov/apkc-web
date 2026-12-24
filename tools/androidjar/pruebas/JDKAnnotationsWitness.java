import java.lang.annotation.*;
@Documented @Inherited @Retention(RetentionPolicy.RUNTIME) @Target(ElementType.TYPE)
@interface JDKAnnotationsWitness {}
@JDKAnnotationsWitness @SuppressWarnings("unchecked")
class JDKAnnotatedClass {}
