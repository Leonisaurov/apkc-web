import unittest
import apply_utility as u


class UtilityProofTest(unittest.TestCase):
    def test_explicit_nongeneric_owner_only(self):
        source=["package java.util {", "  public class Utility {", "    method public static <T> T id(T);", "  }",
                "  public class Generic<T> {", "    method public static <T> T id(T);", "  }",
                "  public class Child extends java.util.Utility {", "    method public static <T> T id(T);", "  }",
                "  public class Instance {", "    method public <T> T id(T);", "  }", "}"]
        proof,excluded=u.source_owners(source)
        self.assertEqual(list(proof),["java/util/Utility"])
        self.assertEqual(proof["java/util/Utility"]["line"],2)
        self.assertEqual(proof["java/util/Utility"]["endLine"],4)
        self.assertEqual(len(excluded),3)

    def test_duplicate_owner_fails_closed(self):
        block=["  public final class Utility {", "    method public static <T> T id(T);", "  }"]
        with self.assertRaises(ValueError):u.source_owners(["package java.util {"]+block+block+["}"])

    def test_unrecognized_member_boundary_fails_closed(self):
        with self.assertRaises(ValueError):u.source_owners(["package java.util {", "  public class Utility {", "unexpected", "  }", "}"])
