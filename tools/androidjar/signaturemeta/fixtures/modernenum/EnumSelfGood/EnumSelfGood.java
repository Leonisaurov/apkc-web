import java.util.concurrent.TimeUnit;
import java.util.stream.Collector;
class EnumSelfGood {
    static <E extends Enum<E>> E preserve(E value) { return value; }
    TimeUnit time(TimeUnit value) { return preserve(value); }
    Collector.Characteristics kind(Collector.Characteristics value) { return preserve(value); }
}
