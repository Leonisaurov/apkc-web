import java.util.List;
import java.util.Spliterator;
import java.util.Spliterators;
public class SpliteratorBad { public Spliterator<String> f(List<Integer> s) { return Spliterators.spliterator(s,0); } }
