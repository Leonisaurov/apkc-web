import java.io.IOException;
import java.io.PrintWriter;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Locale;
import java.util.stream.Stream;
import javax.tools.Diagnostic;
import javax.tools.DiagnosticCollector;
import javax.tools.JavaCompiler;
import javax.tools.JavaFileObject;
import javax.tools.StandardJavaFileManager;
import javax.tools.ToolProvider;

/** Genuine javac source oracle; no execution or loading of any SDK class. */
public class ArgumentedEnumOracle {
    static final String[] CASES = {
        "PaintEnumGood", "PaintEnumCtorBad", "PaintEnumCrossBad",
        "PaintEnumHiddenBad", "PaintEnumBoundBad", "PaintEnumCompareBad"
    };
    public static void main(String[] args) throws IOException {
        if (args.length < 3) throw new IllegalArgumentException("fixture-root new-dir NAME=JAR...");
        Path fixtures = Path.of(args[0]), out = Path.of(args[1]);
        Files.createDirectory(out);
        JavaCompiler compiler = ToolProvider.getSystemJavaCompiler();
        if (compiler == null) throw new IllegalStateException("JDK javac required");
        for (String arg : Arrays.copyOfRange(args, 2, args.length)) {
            int eq = arg.indexOf('=');
            if (eq <= 0) throw new IllegalArgumentException(arg);
            String name = arg.substring(0, eq), jar = arg.substring(eq+1);
            for (String test : CASES) {
                if (name.startsWith("base") && !test.endsWith("Good")) continue;
                Path dir = out.resolve(name).resolve(test), classes = dir.resolve("classes");
                Files.createDirectories(classes);
                var diagnostics = new DiagnosticCollector<JavaFileObject>();
                boolean ok;
                try (StandardJavaFileManager fm = compiler.getStandardFileManager(diagnostics, Locale.ROOT, null);
                     PrintWriter writer = new PrintWriter(Files.newBufferedWriter(dir.resolve("javac.log")))) {
                    var sources = fm.getJavaFileObjects(fixtures.resolve(test).resolve(test+".java").toFile());
                    ok = Boolean.TRUE.equals(compiler.getTask(writer, fm, diagnostics,
                            Arrays.asList("-source","8","-target","8","-bootclasspath",jar,"-d",classes.toString()),
                            null,sources).call());
                    for (Diagnostic<? extends JavaFileObject> diagnostic : diagnostics.getDiagnostics()) {
                        writer.println(diagnostic.getKind()+" "+diagnostic.getCode()+" line="+diagnostic.getLineNumber()+": "+diagnostic.getMessage(Locale.ROOT));
                    }
                }
                long count;
                try (Stream<Path> f = Files.walk(classes)) {
                    count = f.filter(p->p.toString().endsWith(".class")).count();
                }
                var codes = new ArrayList<String>();
                for (var diagnostic : diagnostics.getDiagnostics())
                    if (diagnostic.getKind()==Diagnostic.Kind.ERROR) codes.add(diagnostic.getCode());
                System.out.printf("%s\t%s\t%s\t%d\t%s%n",name,test,ok,count,String.join(",",codes));
            }
        }
    }
}
