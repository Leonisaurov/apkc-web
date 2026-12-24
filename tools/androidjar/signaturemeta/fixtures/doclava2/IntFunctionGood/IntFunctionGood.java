import java.util.function.ToIntFunction;
public class IntFunctionGood { public int f(ToIntFunction<String> c) { return c.applyAsInt("ok"); } }
