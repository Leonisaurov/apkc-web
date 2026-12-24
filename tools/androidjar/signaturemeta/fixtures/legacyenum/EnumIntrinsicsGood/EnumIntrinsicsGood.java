import java.util.stream.Collector.Characteristics;
class EnumIntrinsicsGood {
    static Characteristics choose() {
        Characteristics[] all = Characteristics.values();
        Characteristics found = Characteristics.valueOf("CONCURRENT");
        return found == null ? all[0] : found;
    }
}
