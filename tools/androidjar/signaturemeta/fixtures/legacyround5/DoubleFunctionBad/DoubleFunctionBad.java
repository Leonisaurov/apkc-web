import java.util.function.DoubleFunction;
public class DoubleFunctionBad { public Integer f(DoubleFunction<String> v) { return v.apply(1.0); } }
