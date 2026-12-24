import java.util.Objects;
import java.util.function.Supplier;
public class ObjectsBad { public Number f(Number n,Supplier<String> s) { return Objects.requireNonNullElseGet(n,s); } }
