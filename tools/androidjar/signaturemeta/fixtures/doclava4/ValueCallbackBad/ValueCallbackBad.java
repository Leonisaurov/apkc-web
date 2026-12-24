import android.webkit.ValueCallback;
class ValueCallbackBad {
    void deliver(ValueCallback<String> callback) {
        callback.onReceiveValue(Integer.valueOf(1));
    }
}
