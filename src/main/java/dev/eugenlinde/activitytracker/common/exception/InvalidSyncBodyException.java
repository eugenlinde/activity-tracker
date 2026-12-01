package dev.eugenlinde.activitytracker.common.exception;

public class InvalidSyncBodyException extends RuntimeException {
    public InvalidSyncBodyException(String message) {
        super(message, null, false, false);
    }

    public static InvalidSyncBodyException notReadable() {
        return new InvalidSyncBodyException("Sync body is not readable");
    }

    public static InvalidSyncBodyException tooManyEntries() {
        return new InvalidSyncBodyException("A sync carries at most 1000 entries");
    }
}
