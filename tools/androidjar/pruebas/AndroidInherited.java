public final class AndroidInherited {
  void backup(android.app.backup.FileBackupHelper h, android.os.ParcelFileDescriptor f) { h.writeNewStateDescription(f); }
  void prefs(android.app.backup.SharedPreferencesBackupHelper h, android.os.ParcelFileDescriptor f) { h.writeNewStateDescription(f); }
  void cookie(android.webkit.CookieSyncManager s) { s.run(); }
}
