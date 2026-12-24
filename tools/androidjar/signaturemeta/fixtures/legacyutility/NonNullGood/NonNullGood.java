import java.util.Objects;
import java.util.function.Supplier;
public class NonNullGood { public String f(Supplier<String> s) { return Objects.requireNonNull("a",s); } }
