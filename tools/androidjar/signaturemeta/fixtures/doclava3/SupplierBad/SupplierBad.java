import java.util.function.Supplier;
public class SupplierBad { public Integer f(Supplier<String> v) { return v.get(); } }
