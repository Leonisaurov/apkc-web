import java.io.IOException;
import java.util.Optional;
import java.util.function.Supplier;
class OptionalThrowGood {
    String unwrap(Optional<String> value, Supplier<IOException> missing) throws IOException {
        return value.orElseThrow(missing);
    }
}
