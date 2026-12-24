import java.util.function.BiConsumer;
import java.util.function.IntFunction;
import java.util.function.Supplier;
class LeafFunctionsGood {
    String use(Supplier<String> supplier, IntFunction<String> convert, BiConsumer<String,Integer> consumer) {
        String value = supplier.get();
        consumer.accept(value, Integer.valueOf(value.length()));
        return convert.apply(value.length());
    }
}
