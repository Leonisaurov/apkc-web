import java.lang.annotation.*;
@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE)
@interface JDKAnnotationsNegative { }
class JDKNegativeClass {
    @JDKAnnotationsNegative int field;
}
