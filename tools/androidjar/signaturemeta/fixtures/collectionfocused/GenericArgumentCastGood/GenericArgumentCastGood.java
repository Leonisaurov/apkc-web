import java.util.Iterator;
import java.util.Optional;
class GenericArgumentCastGood {
    String choose(Iterator<String> values, Optional<String> optional) {
        return optional.orElse(values.next());
    }
}
