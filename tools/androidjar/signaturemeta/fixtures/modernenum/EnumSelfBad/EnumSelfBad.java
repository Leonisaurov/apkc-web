import java.util.concurrent.TimeUnit;
import java.util.stream.Collector;
class EnumSelfBad {
    static <E extends Enum<E>> E preserve(E value) { return value; }
    Collector.Characteristics kind(TimeUnit value) { return preserve(value); }
}
