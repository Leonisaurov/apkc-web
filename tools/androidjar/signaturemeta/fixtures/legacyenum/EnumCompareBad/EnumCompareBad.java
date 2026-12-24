import java.util.stream.Collector.Characteristics;
class EnumCompareBad {
    static int compare(Characteristics a) { return a.compareTo("not-an-enum"); }
}
