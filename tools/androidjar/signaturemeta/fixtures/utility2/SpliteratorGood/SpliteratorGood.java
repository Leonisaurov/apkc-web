import java.util.List;
import java.util.Spliterator;
import java.util.Spliterators;
public class SpliteratorGood { public Spliterator<Number> f(List<Integer> s) { return Spliterators.spliterator(s,0); } }
