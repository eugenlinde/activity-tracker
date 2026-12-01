package dev.eugenlinde.activitytracker.common.exception;

public class SyncTokenNotFoundException extends RuntimeException {
    public SyncTokenNotFoundException() {
        super("Sync token not found");
    }
}
