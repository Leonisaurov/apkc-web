import java.util.function.DoubleFunction;
public class DoubleFunctionBad { public Integer f(DoubleFunction<String> d) { return d.apply(1.5); } }
