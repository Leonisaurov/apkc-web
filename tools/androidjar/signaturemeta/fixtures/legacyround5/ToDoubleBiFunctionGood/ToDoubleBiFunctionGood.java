import java.util.function.ToDoubleBiFunction;
public class ToDoubleBiFunctionGood { public double f(ToDoubleBiFunction<String,Integer> v) { return v.applyAsDouble("a",Integer.valueOf(1)); } }
