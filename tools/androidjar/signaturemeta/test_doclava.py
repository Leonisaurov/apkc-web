import unittest
import apply_doclava as doclava


class DoclavaProjectionTest(unittest.TestCase):
    def source(self, member="    method public abstract T get();"):
        return ["package java.lang {", "  public class Object {", "    ctor public Object();", "  }", "}",
                "package java.util.function {", "  public abstract interface Foo<T> {", member, "  }",
                "  public abstract interface Bar<T> implements java.util.function.Foo {", "    method public abstract T get();", "  }", "}"]

    def test_exact_lines_and_raw_parent_quarantine(self):
        source=self.source()
        projected,admitted,excluded=doclava.project(source)
        lines=projected.splitlines()
        self.assertEqual(len(lines),len(source))
        self.assertEqual(lines[7],source[7])
        self.assertEqual(lines[2],"") # Object index only
        self.assertEqual(lines[9],"")
        self.assertEqual(admitted,["java/util/function/Foo"])
        self.assertEqual(excluded[0]["line"],10)

    def test_unsupported_member_excludes_owner(self):
        source=self.source("    method public abstract T get() throws java.lang.Exception;")
        with self.assertRaises(ValueError):doclava.project(source)

    def test_unrecognized_package_contents_fail_closed(self):
        source=self.source()
        source.insert(-1,"  unexpected")
        with self.assertRaises(ValueError):doclava.project(source)


class ExpandedDoclavaTest(unittest.TestCase):
    def source(self):
        return ["package java.lang {", "  public class Object {", "    ctor public Object();", "  }", "}",
                "package java.util {", "  public abstract interface A<T> {", "    method public abstract T get();",
                "    field public static final int FLAG = 1; // 0x1", "  }",
                "  public abstract interface B<T> {", "    method public abstract java.util.A<T> get();", "  }",
                "  public abstract interface C<T> implements java.util.B {", "    method public abstract T get();", "  }", "}"]

    def test_constants_retained_and_raw_parent_not_parsed(self):
        source=self.source()
        out,admitted,excluded=doclava.project_expanded(source)
        self.assertEqual(out[8],source[8])
        self.assertIn("java/util/A",admitted)
        self.assertIn("java/util/B",admitted)
        self.assertNotIn("java/util/C",admitted)
        self.assertEqual(len(excluded),1)

    def test_unresolved_owner_and_dependent_quarantined(self):
        import json
        from pathlib import Path
        from unittest.mock import patch
        def issue(owner,line):return {"issues":[{"owner":owner,"source":{"file":"current.txt","line":line},"reason":"unresolved type Q"}]}
        reports=[issue("java/util/A",8),issue("java/util/B",12),{"issues":[],"classes":[],"methods":[]}]
        with patch.object(doclava.subprocess,"check_output",side_effect=[json.dumps(r).encode() for r in reports]):
            projection,admitted,excluded,quarantine,report=doclava.extract_closed(self.source(),Path("extractor"))
        self.assertEqual(admitted,[])
        self.assertEqual([q["owner"] for q in quarantine],["java/util/A","java/util/B"])
        self.assertNotIn("public abstract interface A",projection)

    def test_unassigned_error_blocks(self):
        import json
        from pathlib import Path
        from unittest.mock import patch
        r={"issues":[{"owner":"","source":{"file":"current.txt","line":8},"reason":"unresolved type Q"}]}
        with patch.object(doclava.subprocess,"check_output",return_value=json.dumps(r).encode()):
            with self.assertRaises(ValueError):doclava.extract_closed(self.source(),Path("extractor"))

class AndroidInterfaceProjectionTest(unittest.TestCase):
    def source(self):
        return [
            "package java.lang {",
            "  public class Object {",
            "    ctor public Object();",
            "  }",
            "}",
            "package android.example {",
            "  public abstract interface Callback<Result> {",
            "    method public abstract Result get(Result);",
            "  }",
            "  public abstract interface Raw<T> implements java.util.List {",
            "    method public abstract T get();",
            "  }",
            "  public abstract interface Bound<T extends java.lang.Number> {",
            "    method public abstract T get();",
            "  }",
            "  public static abstract interface Outer.Nested<T> {",
            "    method public abstract T get();",
            "  }",
            "  public abstract interface WithThrows<T> {",
            "    method public abstract T get() throws java.lang.Exception;",
            "  }",
            "  public class Generic<T> {",
            "    ctor public Generic();",
            "  }",
            "}",
            "package java.util.function {",
            "  public abstract interface Function<T> {",
            "    method public abstract T apply(T);",
            "  }",
            "}",
        ]

    def test_projection_retains_android_source_verbatim_only_explicitly(self):
        source=self.source()
        old, admitted_old, _ = doclava.project_expanded(source)
        projected,admitted,excluded=doclava.project_expanded(source,android_interfaces=True)
        self.assertNotIn("android/example/Callback",admitted_old)
        self.assertEqual(old[7],"")
        self.assertEqual(projected[6:9],source[6:9])
        self.assertEqual(set(admitted),{"android/example/Callback","java/util/function/Function"})
        self.assertEqual(len(projected),len(source))
        self.assertEqual(len(excluded),4)
        for i in (9,12,15,18,21):
            self.assertEqual(projected[i],"")

    def test_android_unresolved_dependency_quarantine_preserves_original_line(self):
        import json
        from pathlib import Path
        from unittest.mock import patch
        source=self.source()
        reports=[
            {"issues":[{"owner":"android/example/Callback","source":{"file":"current.txt","line":8},"reason":"unresolved type Missing"}]},
            {"issues":[],"classes":[],"methods":[]},
        ]
        with patch.object(doclava.subprocess,"check_output",side_effect=[json.dumps(r).encode() for r in reports]):
            projection,admitted,excluded,quarantine,_=doclava.extract_closed(source,Path("extractor"),android_interfaces=True)
        self.assertEqual(admitted,["java/util/function/Function"])
        self.assertEqual(quarantine[0]["owner"],"android/example/Callback")
        self.assertEqual(quarantine[0]["declaration"],source[6].strip())
        self.assertIn("unresolved type Missing",quarantine[0]["issues"][0]["reason"])
        self.assertNotIn("interface Callback",projection)
