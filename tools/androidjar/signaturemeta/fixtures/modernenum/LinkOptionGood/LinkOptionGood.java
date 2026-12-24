import java.nio.file.LinkOption;
import java.nio.file.CopyOption;
import java.nio.file.OpenOption;
class LinkOptionGood {
    CopyOption copy(LinkOption value) { return value; }
    OpenOption open(LinkOption value) { return value; }
}
