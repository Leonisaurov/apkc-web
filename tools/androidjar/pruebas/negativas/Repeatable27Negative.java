import java.lang.annotation.*;
@Documented
@Inherited
@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE)
@Repeatable(JDKAnnotationContainer.class)
@interface Repeatable27Negative {}
@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE)
@interface JDKAnnotationContainer { Repeatable27Negative[] value(); }
@Repeatable27Negative @Repeatable27Negative @SuppressWarnings("unchecked")
class JDKAnnotatedClass {}
