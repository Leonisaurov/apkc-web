import java.util.function.Supplier;
class LeafFunctionsBad {
    Integer use(Supplier<String> supplier) { return supplier.get(); }
}
