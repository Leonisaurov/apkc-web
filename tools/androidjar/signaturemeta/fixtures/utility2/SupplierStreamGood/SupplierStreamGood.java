import java.util.Spliterator;
import java.util.function.Supplier;
import java.util.stream.Stream;
import java.util.stream.StreamSupport;
public class SupplierStreamGood { public Stream<String> f(Supplier<Spliterator<String>> s) { return StreamSupport.stream(s,0,false); } }
