import java.util.Collection;
import java.util.Iterator;
import java.util.List;
import java.util.ListIterator;
import java.util.Optional;
import java.util.Spliterator;
import java.util.function.Function;
import java.util.function.ToIntFunction;
import java.util.stream.BaseStream;
import java.util.stream.Collector;
import java.util.stream.IntStream;
import java.util.stream.Stream;
class CollectionGood {
    String first(List<String> input) {
        Collection<String> collection = input;
        Iterable<String> iterable = collection;
        Iterator<String> iterator = iterable.iterator();
        ListIterator<String> listIterator = input.listIterator();
        Spliterator<String> spliterator = collection.spliterator();
        Stream<String> stream = collection.stream();
        BaseStream<String,Stream<String>> base = stream;
        Optional<String> maybe = stream.findFirst();
        return maybe.orElse(iterator.next());
    }
    List<String> collect(Stream<String> stream, Collector<String,?,List<String>> collector) {
        return stream.collect(collector);
    }
    Stream<Integer> map(Stream<String> stream, Function<String,Integer> convert) {
        return stream.map(convert);
    }
    BaseStream<Integer,IntStream> ints(Stream<String> stream, ToIntFunction<String> convert) {
        return stream.mapToInt(convert);
    }
    Stream<String> builder(Stream.Builder<String> builder) {
        return builder.add("text").build();
    }
}
