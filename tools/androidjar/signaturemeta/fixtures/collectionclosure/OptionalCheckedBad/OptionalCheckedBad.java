import java.io.IOException;
import java.util.Optional;
import java.util.function.Supplier;
class OptionalCheckedBad {
    String wrong(Optional<String> value, Supplier<IOException> missing) {
        return value.orElseThrow(missing);
    }
}
