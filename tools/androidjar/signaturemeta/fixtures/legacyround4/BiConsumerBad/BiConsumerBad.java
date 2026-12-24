import java.util.function.BiConsumer;
public class BiConsumerBad { public void f(BiConsumer<String,Integer> v) { v.accept(Integer.valueOf(1),"a"); } }
