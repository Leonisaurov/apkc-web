import java.util.Spliterator;
import java.util.function.Consumer;
public class SpliteratorBad { public boolean f(Spliterator<String> s, Consumer<Integer> c) { return s.tryAdvance(c); } }
