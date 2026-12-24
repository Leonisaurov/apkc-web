import java.util.function.DoubleFunction;
public class DoubleFunctionGood { public String f(DoubleFunction<String> v) { return v.apply(1.0); } }
