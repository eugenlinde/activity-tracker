package dev.eugenlinde.activitytracker.share.dto;

public record ShareCreatedResponse(
        Long id,
        String email,
        String name,
        String password
) {
}
