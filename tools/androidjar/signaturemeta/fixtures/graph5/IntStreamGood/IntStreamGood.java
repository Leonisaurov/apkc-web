import java.util.stream.IntStream;
import java.util.stream.Stream;
public class IntStreamGood { public Stream<Integer> f(IntStream s){return s.boxed();} }
