package dev.eugenlinde.activitytracker.common.exception;

public class ViewerNotAllowedException extends RuntimeException {
    public ViewerNotAllowedException() {
        super("This address belongs to an account that cannot be a viewer");
    }
}
