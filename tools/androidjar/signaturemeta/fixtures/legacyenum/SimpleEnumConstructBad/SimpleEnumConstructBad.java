import java.util.stream.Collector.Characteristics;
class SimpleEnumConstructBad {
    Characteristics invalid() { return new Characteristics(); }
}
