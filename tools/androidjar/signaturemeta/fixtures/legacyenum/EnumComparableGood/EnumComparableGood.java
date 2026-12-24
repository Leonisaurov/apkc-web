import java.util.stream.Collector.Characteristics;
class EnumComparableGood {
    static int compare(Characteristics a, Characteristics b) {
        Enum<Characteristics> asEnum = a;
        Comparable<Characteristics> comparable = asEnum;
        return comparable.compareTo(b) + a.compareTo(b);
    }
}
