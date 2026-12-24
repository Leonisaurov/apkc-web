import java.util.function.Supplier;
public class SupplierGood { public String f(Supplier<String> v) { return v.get(); } }
