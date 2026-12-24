import java.util.Iterator;
import java.util.Spliterator;
import java.util.Spliterators;
public class IteratorBad { public Iterator<String> f(Spliterator<Integer> s) { return Spliterators.iterator(s); } }
