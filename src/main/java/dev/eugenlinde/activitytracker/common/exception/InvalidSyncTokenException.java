package dev.eugenlinde.activitytracker.common.exception;

public class InvalidSyncTokenException extends RuntimeException {
    public InvalidSyncTokenException() {
        super("Unauthorized");
    }
}
