import java.util.Objects;
import java.util.function.Supplier;
public class ElseGetGood { public Number f(Number n,Supplier<Integer> s) { return Objects.requireNonNullElseGet(n,s); } }
