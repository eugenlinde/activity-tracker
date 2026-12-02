package dev.eugenlinde.activitytracker.common.exception;

public class DemoNotAvailableException extends RuntimeException {
    public DemoNotAvailableException() {
        super("Demo is not available");
    }
}
