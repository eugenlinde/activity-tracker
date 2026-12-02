package dev.eugenlinde.activitytracker.authentication.dto;

import dev.eugenlinde.activitytracker.user.model.Role;

public record LoginResponse(String token, Role role) {
}
