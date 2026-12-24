import java.util.Optional;
import java.util.function.Supplier;
class OptionalThrowBad {
    String wrong(Optional<String> value, Supplier<String> bad) { return value.orElseThrow(bad); }
}
