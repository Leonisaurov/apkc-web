import java.util.stream.Collector.Characteristics;
class SimpleEnumWrongTypeBad {
    static <E extends Enum<E>> void require(E first, E second) {}
    enum Other { VALUE }
    void reject(Characteristics value) {
        require(value, Other.VALUE);
    }
}
