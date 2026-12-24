import android.graphics.Paint;
import java.util.stream.Collector;
class EnumContractsBad {
    Collector.Characteristics wrong(Paint.Style value) { return value; }
}
