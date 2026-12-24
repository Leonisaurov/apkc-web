import java.util.function.Consumer;
public class ConsumerBad { public void f(Consumer<String> v) { v.accept(Integer.valueOf(1)); } }
