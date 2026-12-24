import java.util.function.ObjIntConsumer;
public class ObjIntConsumerBad { public void f(ObjIntConsumer<String> v) { v.accept(Integer.valueOf(1),1); } }
