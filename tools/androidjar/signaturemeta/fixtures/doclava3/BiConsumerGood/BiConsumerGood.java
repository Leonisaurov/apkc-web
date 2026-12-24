import java.util.function.BiConsumer;
public class BiConsumerGood { public void f(BiConsumer<String,Integer> v) { v.accept("a",Integer.valueOf(1)); } }
