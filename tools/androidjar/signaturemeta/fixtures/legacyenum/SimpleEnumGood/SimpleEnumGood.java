import java.util.stream.Collector.Characteristics;
class SimpleEnumGood {
    static <E extends Enum<E>> E same(E value) { return value; }
    static Characteristics witness() {
        Characteristics[] values = Characteristics.values();
        Characteristics value = Characteristics.valueOf("CONCURRENT");
        Enum<Characteristics> asEnum = value;
        Comparable<Characteristics> comparable = asEnum;
        if (comparable.compareTo(values[0]) == value.compareTo(values[0])) {
            return same(value);
        }
        return values[0];
    }
}
