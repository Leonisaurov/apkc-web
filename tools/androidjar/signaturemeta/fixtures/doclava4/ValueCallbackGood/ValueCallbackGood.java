import android.webkit.ValueCallback;
class ValueCallbackGood {
    void deliver(ValueCallback<String> callback, String text) {
        callback.onReceiveValue(text);
    }
}
