package dev.eugenlinde.activitytracker.common.exception;

public class BodyFatEntryNotFoundException extends RuntimeException {
    public BodyFatEntryNotFoundException() {
        super("Body fat entry not found");
    }
}
