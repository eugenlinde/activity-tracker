package dev.eugenlinde.activitytracker.share.dto;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;

public record ShareResponse(
        @NotNull Long id,
        @NotNull Long ownerId,
        @Email @NotNull @NotBlank String email,
        String name
) {
}
