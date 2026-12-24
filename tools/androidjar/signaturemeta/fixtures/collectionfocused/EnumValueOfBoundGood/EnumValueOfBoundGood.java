import java.util.stream.Collector;
class EnumValueOfBoundGood {
    Collector.Characteristics parse(Class<Collector.Characteristics> type, String value) {
        return Enum.valueOf(type, value);
    }
}
