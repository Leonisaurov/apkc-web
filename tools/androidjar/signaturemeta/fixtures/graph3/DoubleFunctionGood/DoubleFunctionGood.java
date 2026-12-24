import java.util.function.DoubleFunction;
public class DoubleFunctionGood { public String f(DoubleFunction<String> d) { return d.apply(1.5); } }
