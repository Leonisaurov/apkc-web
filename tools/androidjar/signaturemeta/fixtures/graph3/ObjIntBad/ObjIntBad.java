import java.util.function.ObjIntConsumer;
public class ObjIntBad { public void f(ObjIntConsumer<String> c) { c.accept(Integer.valueOf(1),1); } }
