import java.util.function.ToIntBiFunction;
public class ToIntBiFunctionGood { public int f(ToIntBiFunction<String,Integer> v) { return v.applyAsInt("a",Integer.valueOf(1)); } }
