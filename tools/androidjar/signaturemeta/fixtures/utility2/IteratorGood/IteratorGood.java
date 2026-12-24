import java.util.Iterator;
import java.util.Spliterator;
import java.util.Spliterators;
public class IteratorGood { public Iterator<Number> f(Spliterator<Integer> s) { return Spliterators.iterator(s); } }
