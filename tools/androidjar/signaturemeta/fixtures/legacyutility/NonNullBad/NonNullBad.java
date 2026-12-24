import java.util.Objects;
import java.util.function.Supplier;
public class NonNullBad { public String f(Supplier<Integer> s) { return Objects.requireNonNull("a",s); } }
