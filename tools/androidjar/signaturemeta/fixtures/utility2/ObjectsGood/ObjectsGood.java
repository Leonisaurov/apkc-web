import java.util.Objects;
import java.util.function.Supplier;
public class ObjectsGood { public Number f(Number n,Supplier<Integer> s) { return Objects.requireNonNullElseGet(n,s); } }
