import java.lang.annotation.*;
@Documented
@Inherited
@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE)
@Repeatable(JDKAnnotationContainer.class)
@interface Repeatable27Witness {}
@Documented
@Inherited
@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE)
@interface JDKAnnotationContainer { Repeatable27Witness[] value(); }
@Repeatable27Witness @Repeatable27Witness @SuppressWarnings("unchecked")
class JDKAnnotatedClass {}
