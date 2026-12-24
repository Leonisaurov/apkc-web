import java.util.function.Consumer;
public class ConsumerBad { public void f(Consumer<String> c) { c.accept(Integer.valueOf(1)); } }
