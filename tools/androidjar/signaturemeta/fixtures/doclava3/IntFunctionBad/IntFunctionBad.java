import java.util.function.IntFunction;
public class IntFunctionBad { public Integer f(IntFunction<String> v) { return v.apply(1); } }
