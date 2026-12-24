import android.util.LongSparseArray;
class SparseBad {
    void write(LongSparseArray<String> array) {
        array.put(4L, Integer.valueOf(3));
    }
}
