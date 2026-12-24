import android.app.LoaderManager;
import android.content.Loader;
class LoaderCallbacksGood {
    void finish(LoaderManager.LoaderCallbacks<String> callbacks, Loader<String> loader) {
        callbacks.onLoadFinished(loader, "ready");
    }
}
