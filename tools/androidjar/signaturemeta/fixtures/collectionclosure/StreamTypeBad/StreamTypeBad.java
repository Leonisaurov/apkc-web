import java.util.Collection;
import java.util.stream.Stream;
class StreamTypeBad {
    Stream<Integer> wrong(Collection<String> input) { return input.stream(); }
}
