import android.graphics.Paint;
import java.util.stream.Collector;
class EnumContractsGood {
    Paint.Style[] styles() { return Paint.Style.values(); }
    Paint.Style style(String value) { return Paint.Style.valueOf(value); }
    Collector.Characteristics[] kinds() { return Collector.Characteristics.values(); }
    Enum<?> enumStyle(Paint.Style value) { return value; }
}
