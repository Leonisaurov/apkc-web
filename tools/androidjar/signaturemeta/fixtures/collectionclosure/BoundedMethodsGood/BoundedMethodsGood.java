import java.io.IOException;
import java.util.Optional;
import java.util.function.Supplier;
import java.util.stream.Collector;
class BoundedMethodsGood {
    Collector.Characteristics parse(String value) {
        return Enum.valueOf(Collector.Characteristics.class, value);
    }
    String unwrap(Optional<String> value, Supplier<IOException> missing) throws IOException {
        return value.orElseThrow(missing);
    }
}
