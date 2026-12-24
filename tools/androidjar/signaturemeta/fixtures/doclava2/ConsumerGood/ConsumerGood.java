import java.util.function.Consumer;
public class ConsumerGood { public void f(Consumer<String> c) { c.accept("ok"); } }
