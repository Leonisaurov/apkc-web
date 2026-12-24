import android.util.LongSparseArray;
class SparseGood {
    String read(LongSparseArray<String> array) {
        array.put(4L, "value");
        return array.get(4L);
    }
}
