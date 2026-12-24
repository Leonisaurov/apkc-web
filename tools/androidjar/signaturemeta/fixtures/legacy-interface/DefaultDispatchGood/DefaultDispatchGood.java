import java.util.function.IntUnaryOperator;
public class DefaultDispatchGood { public int f(IntUnaryOperator a,IntUnaryOperator b){return a.andThen(b).applyAsInt(1);} }
