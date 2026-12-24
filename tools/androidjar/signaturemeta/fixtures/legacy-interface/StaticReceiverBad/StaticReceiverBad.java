import java.util.function.IntUnaryOperator;
public class StaticReceiverBad { public IntUnaryOperator f(){return IntUnaryOperator.andThen(IntUnaryOperator.identity());} }
