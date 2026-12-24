import java.io.PrintWriter;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Locale;
import java.util.Map;
import java.util.TreeMap;
import java.util.stream.Stream;
import javax.tools.Diagnostic;
import javax.tools.DiagnosticCollector;
import javax.tools.JavaCompiler;
import javax.tools.JavaFileObject;
import javax.tools.StandardJavaFileManager;
import javax.tools.ToolProvider;

/** Actual javac source compiler against exact provided SDKs, no target execution. */
public class CollectionClosureOracle {
    public static void main(String[] args) throws Exception {
        Path fixtures=Path.of(args[0]), manifest=Path.of(args[1]), out=Path.of(args[2]);
        Files.createDirectory(out);
        JavaCompiler compiler=ToolProvider.getSystemJavaCompiler();
        if (compiler==null) throw new IllegalStateException("JDK javac required");
        Map<String,String> targets=new TreeMap<>();
        for (String arg:Arrays.copyOfRange(args,3,args.length)) {
            int eq=arg.indexOf('=');
            if (eq<=0) throw new IllegalArgumentException(arg);
            targets.put(arg.substring(0,eq),arg.substring(eq+1));
        }
        for (String line:Files.readAllLines(manifest)) {
            String[] fields=line.split("\t");
            if (fields.length!=2) throw new IllegalArgumentException(line);
            String target=fields[0],test=fields[1],jar=targets.get(target);
            if (jar==null) throw new IllegalArgumentException(target);
            Path dir=out.resolve(target).resolve(test),classes=dir.resolve("classes");
            Files.createDirectories(classes);
            var diagnostics=new DiagnosticCollector<JavaFileObject>();
            boolean ok;
            try (StandardJavaFileManager fm=compiler.getStandardFileManager(diagnostics,Locale.ROOT,null);
                 PrintWriter writer=new PrintWriter(Files.newBufferedWriter(dir.resolve("javac.log")))) {
                var sources=fm.getJavaFileObjects(fixtures.resolve(test).resolve(test+".java").toFile());
                ok=Boolean.TRUE.equals(compiler.getTask(writer,fm,diagnostics,
                    Arrays.asList("-source","8","-target","8","-bootclasspath",jar,"-d",classes.toString()),null,sources).call());
                for (var diagnostic:diagnostics.getDiagnostics())
                    writer.println(diagnostic.getKind()+" "+diagnostic.getCode()+" line="+diagnostic.getLineNumber()+": "+diagnostic.getMessage(Locale.ROOT));
            }
            long count;
            try (Stream<Path> f=Files.walk(classes)) { count=f.filter(x->x.toString().endsWith(".class")).count(); }
            var codes=new ArrayList<String>();
            for (var diagnostic:diagnostics.getDiagnostics()) if (diagnostic.getKind()==Diagnostic.Kind.ERROR) codes.add(diagnostic.getCode());
            System.out.printf("%s\t%s\t%s\t%d\t%s%n",target,test,ok,count,String.join(",",codes));
        }
    }
}
