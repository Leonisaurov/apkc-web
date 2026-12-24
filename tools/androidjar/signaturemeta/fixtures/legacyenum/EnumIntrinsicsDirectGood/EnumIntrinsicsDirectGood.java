import java.util.stream.Collector.Characteristics;
class EnumIntrinsicsDirectGood {
    static Characteristics[] all() { return Characteristics.values(); }
    static Characteristics one() { return Characteristics.valueOf("CONCURRENT"); }
}
